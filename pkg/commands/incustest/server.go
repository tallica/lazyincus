// Package incustest is an Incus daemon for tests: a client that answers the
// listing calls lazyincus makes from fixed data, and applies the changes
// it asks for to what those then return.
package incustest

import (
	"cmp"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	incus "github.com/lxc/incus/v7/client"
	"github.com/lxc/incus/v7/shared/api"
)

// Server answers the listing calls lazyincus makes from its fields. It
// embeds the interface it stands in for, left nil, so a call it doesn't
// implement panics rather than quietly returning nothing. Make one with New.
type Server struct {
	incus.InstanceServer

	Instances []api.InstanceFull
	Images    []api.Image
	Networks  []api.Network
	Profiles  []api.Profile
	Pools     []api.StoragePool
	Metrics   string
	Resources *api.Resources
	// MemberMetrics makes it a cluster: GetMetrics by member.
	MemberMetrics map[string]string
	// Volumes by storage pool.
	Volumes map[string][]api.StorageVolume
	// PoolSpace by pool; VolumeUsage in bytes and VolumeSnapshots by volume
	// name.
	PoolSpace       map[string]api.ResourcesStoragePoolSpace
	VolumeUsage     map[string]uint64
	VolumeSnapshots map[string][]api.StorageVolumeSnapshot
	// NetworkLeases by network, then by the project that sees them - the
	// daemon lists only the asking project's. NetworkStates by network. A
	// network missing from either is not found, as leases on an unmanaged
	// one are.
	NetworkLeases map[string]map[string][]api.NetworkLease
	NetworkStates map[string]api.NetworkState
	// ConsoleLogs by instance name: what each read of its console log
	// returns.
	ConsoleLogs map[string]string
	// NetworkACLs by name, NetworkForwards by network.
	NetworkACLs     map[string]api.NetworkACL
	NetworkForwards map[string][]api.NetworkForward
	// InstancesError fails the instance listings alone, as for a client
	// allowed the images but not the instances.
	InstancesError error
	// RebuildErrors fails RebuildInstanceFromImage for the instances named;
	// OnRebuild, when set, is called with the name as each one starts.
	RebuildErrors map[string]error
	OnRebuild     func(name string)
	// ImageErrors fails GetImage for the fingerprints named.
	ImageErrors map[string]error
	// Version is what GetServer reports, URL where GetConnectionInfo says
	// the daemon is.
	Version string
	URL     string
	// NoOCI makes it an Incus 6.0, without the instance_oci extension.
	NoOCI bool

	// project is what UseProject scoped this copy to, target what UseTarget did.
	project, target string

	// state is shared by every copy UseProject makes: what a test changes
	// while the app is running.
	state *state
}

type state struct {
	mutex     sync.Mutex
	down      bool
	listings  int
	instances []api.InstanceFull
	changed   bool
	images    []api.Image
	// imagesSet is changed's counterpart for images.
	imagesSet bool
	listeners []*listener
	// held and heldOpened are HoldListen's.
	held, heldOpened chan struct{}
	// imagesHeld is HoldImages'.
	imagesHeld chan struct{}
	// operations are what the operations listings return; cancelled, the
	// IDs DeleteOperation was asked for.
	operations []api.Operation
	cancelled  []string
	// url is SetURL's, in place of URL.
	url string
	// warnings are what GetWarnings returns, updated in place.
	warnings []api.Warning
	// rebuilds are RebuildInstanceFromImage's, as instance=alias, or fingerprint for a local image.
	rebuilds []string
	// imageLookups are GetImage's fingerprints, in order.
	imageLookups []string
}

// New is a Server answering from fixture.
func New(fixture Server) *Server {
	fixture.state = &state{}

	return &fixture
}

func (s *Server) shared() *state {
	return s.state
}

// SetURL moves where GetConnectionInfo says the daemon is, while the app is
// running: URL is copied into every client UseProject makes.
func (s *Server) SetURL(url string) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.url = url
}

// SetInstances replaces the instances while the app is running.
func (s *Server) SetInstances(instances []api.InstanceFull) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.instances = instances
	shared.changed = true
}

// SetImages replaces the images while the app is running.
func (s *Server) SetImages(images []api.Image) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.images = images
	shared.imagesSet = true
}

// HoldImages has the image listings wait until release, as a slow
// daemon's would.
func (s *Server) HoldImages() (release func()) {
	held := make(chan struct{})

	shared := s.shared()
	shared.mutex.Lock()
	shared.imagesHeld = held
	shared.mutex.Unlock()

	return sync.OnceFunc(func() { close(held) })
}

func (s *Server) images() []api.Image {
	shared := s.shared()

	shared.mutex.Lock()
	held := shared.imagesHeld
	shared.mutex.Unlock()

	if held != nil {
		<-held
	}

	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	if shared.imagesSet {
		return slices.Clone(shared.images)
	}

	return slices.Clone(s.Images)
}

// DeleteImage drops the image from what the listings return.
func (s *Server) DeleteImage(fingerprint string) (incus.Operation, error) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	if !shared.imagesSet {
		shared.images, shared.imagesSet = slices.Clone(s.Images), true
	}

	kept := slices.DeleteFunc(slices.Clone(shared.images), func(image api.Image) bool { return image.Fingerprint == fingerprint })
	if len(kept) == len(shared.images) {
		return nil, api.StatusErrorf(http.StatusNotFound, "Image not found")
	}
	shared.images = kept

	return doneOperation{}, nil
}

// SetDown makes every listing fail the way an unreachable daemon's does,
// and drops the open event streams.
func (s *Server) SetDown(down bool) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.down = down

	if down {
		shared.dropListeners()
	}
}

// errUnreachable is what the client returns for a daemon it never reached.
var errUnreachable = &url.Error{Op: "Get", URL: "https://incustest/1.0", Err: errors.New("connection refused")}

// reachable is errUnreachable while the daemon is down.
func (s *Server) reachable() error {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	if shared.down {
		return errUnreachable
	}

	return nil
}

func (s *Server) instances() ([]api.InstanceFull, error) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.listings++

	if shared.down {
		return nil, errUnreachable
	}

	if s.InstancesError != nil {
		return nil, s.InstancesError
	}

	if shared.changed {
		return slices.Clone(shared.instances), nil
	}

	return slices.Clone(s.Instances), nil
}

// InstanceListings counts the instance listings asked for, any project's.
func (s *Server) InstanceListings() int {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	return shared.listings
}

var _ incus.InstanceServer = &Server{}

func (s *Server) scope() string {
	if s.project == "" {
		return api.ProjectDefaultName
	}

	return s.project
}

func inProject[T any](items []T, project string, projectOf func(T) string) []T {
	return slices.DeleteFunc(slices.Clone(items), func(item T) bool { return projectOf(item) != project })
}

func (s *Server) UseProject(name string) incus.InstanceServer {
	scoped := *s
	scoped.project = name

	return &scoped
}

func (s *Server) GetConnectionInfo() (*incus.ConnectionInfo, error) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	url := s.URL
	if shared.url != "" {
		url = shared.url
	}

	return &incus.ConnectionInfo{Project: s.scope(), URL: url}, nil
}

// GetServer reports Version, and OCI support unless NoOCI.
func (s *Server) GetServer() (*api.Server, string, error) {
	if err := s.reachable(); err != nil {
		return nil, "", err
	}

	server := &api.Server{}
	server.Environment.ServerVersion = s.Version
	if !s.NoOCI {
		server.APIExtensions = []string{"instance_oci"}
	}

	return server, "", nil
}

// GetProject answers for any project, with no config of its own.
func (s *Server) GetProject(name string) (*api.Project, string, error) {
	if err := s.reachable(); err != nil {
		return nil, "", err
	}

	return &api.Project{Name: name}, "", nil
}

func (s *Server) GetProjectNames() ([]string, error) {
	instances, err := s.instances()
	if err != nil {
		return nil, err
	}

	names := []string{api.ProjectDefaultName}

	for _, instance := range instances {
		if !slices.Contains(names, instance.Project) {
			names = append(names, instance.Project)
		}
	}

	return names, nil
}

func (s *Server) GetInstancesFull(api.InstanceType) ([]api.InstanceFull, error) {
	instances, err := s.instances()
	if err != nil {
		return nil, err
	}

	return inProject(instances, s.scope(), func(i api.InstanceFull) string { return i.Project }), nil
}

func (s *Server) GetInstancesFullAllProjects(api.InstanceType) ([]api.InstanceFull, error) {
	return s.instances()
}

func (s *Server) GetInstances(instanceType api.InstanceType) ([]api.Instance, error) {
	instances, err := s.GetInstancesFull(instanceType)

	return plain(instances), err
}

func (s *Server) GetInstancesAllProjects(instanceType api.InstanceType) ([]api.Instance, error) {
	instances, err := s.GetInstancesFullAllProjects(instanceType)

	return plain(instances), err
}

func plain(instances []api.InstanceFull) []api.Instance {
	out := make([]api.Instance, len(instances))
	for i, instance := range instances {
		out[i] = instance.Instance
	}

	return out
}

func (s *Server) GetImages() ([]api.Image, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	return inProject(s.images(), s.scope(), func(i api.Image) string { return i.Project }), nil
}

// GetImage is the image by fingerprint, wherever it lives.
func (s *Server) GetImage(fingerprint string) (*api.Image, string, error) {
	shared := s.shared()
	shared.mutex.Lock()
	shared.imageLookups = append(shared.imageLookups, fingerprint)
	shared.mutex.Unlock()

	if err := s.ImageErrors[fingerprint]; err != nil {
		return nil, "", err
	}

	for _, image := range s.images() {
		if image.Fingerprint == fingerprint {
			return &image, "", nil
		}
	}

	return nil, "", api.StatusErrorf(http.StatusNotFound, "Image not found")
}

// RebuildInstanceFromImage records the rebuild, refusing a running instance as incusd does.
func (s *Server) RebuildInstanceFromImage(_ incus.ImageServer, image api.Image, name string, req api.InstanceRebuildPost) (incus.RemoteOperation, error) {
	refused := false

	_, err := s.updateInstance(name, func(instance *api.InstanceFull) { refused = instance.Status != "Stopped" })
	if err != nil {
		return nil, err
	}

	if refused {
		return nil, api.StatusErrorf(http.StatusBadRequest, "Instance must be stopped to be rebuilt")
	}

	if s.OnRebuild != nil {
		s.OnRebuild(name)
	}

	if err := s.RebuildErrors[name]; err != nil {
		return nil, err
	}

	shared := s.shared()
	shared.mutex.Lock()
	shared.rebuilds = append(shared.rebuilds, name+"="+cmp.Or(req.Source.Alias, image.Fingerprint))
	shared.mutex.Unlock()

	return doneRemoteOperation{}, nil
}

// Rebuilds are the rebuilds asked for so far, as instance=alias.
func (s *Server) Rebuilds() []string {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	return slices.Clone(shared.rebuilds)
}

func (s *Server) ImageLookups() []string {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	return slices.Clone(shared.imageLookups)
}

func (s *Server) GetImagesAllProjects() ([]api.Image, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	return s.images(), nil
}

func (s *Server) GetProfiles() ([]api.Profile, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	return inProject(s.Profiles, s.scope(), func(p api.Profile) string { return p.Project }), nil
}

func (s *Server) GetProfilesAllProjects() ([]api.Profile, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	return slices.Clone(s.Profiles), nil
}

func (s *Server) GetNetworks() ([]api.Network, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	return inProject(s.Networks, s.scope(), func(n api.Network) string { return n.Project }), nil
}

func (s *Server) GetNetworksAllProjects() ([]api.Network, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	return slices.Clone(s.Networks), nil
}

// errNetworkNotFound is the daemon's answer for leases on a network it
// doesn't manage.
var errNetworkNotFound = api.StatusErrorf(404, "Network not found")

func (s *Server) GetNetworkLeases(name string) ([]api.NetworkLease, error) {
	byProject, ok := s.NetworkLeases[name]
	if !ok {
		return nil, errNetworkNotFound
	}

	return slices.Clone(byProject[s.scope()]), nil
}

func (s *Server) GetNetworkState(name string) (*api.NetworkState, error) {
	state, ok := s.NetworkStates[name]
	if !ok {
		return nil, errNetworkNotFound
	}

	return &state, nil
}

func (s *Server) GetNetworkACL(name string) (*api.NetworkACL, string, error) {
	acl, ok := s.NetworkACLs[name]
	if !ok {
		return nil, "", api.StatusErrorf(404, "Network ACL not found")
	}

	return &acl, "", nil
}

func (s *Server) GetNetworkForwards(network string) ([]api.NetworkForward, error) {
	return slices.Clone(s.NetworkForwards[network]), nil
}

func (s *Server) IsClustered() bool {
	return len(s.MemberMetrics) > 0
}

func (s *Server) GetClusterMemberNames() ([]string, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	return slices.Sorted(maps.Keys(s.MemberMetrics)), nil
}

func (s *Server) UseTarget(name string) incus.InstanceServer {
	scoped := *s
	scoped.target = name

	return &scoped
}

func (s *Server) GetMetrics() (string, error) {
	if err := s.reachable(); err != nil {
		return "", err
	}

	if s.target != "" {
		return s.MemberMetrics[s.target], nil
	}

	return s.Metrics, nil
}

func (s *Server) GetServerResources() (*api.Resources, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	return s.Resources, nil
}

func (s *Server) GetStoragePools() ([]api.StoragePool, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	if len(s.Pools) > 0 {
		return slices.Clone(s.Pools), nil
	}

	names := make([]string, 0, len(s.Volumes))
	for pool := range s.Volumes {
		names = append(names, pool)
	}

	slices.Sort(names)

	pools := make([]api.StoragePool, len(names))
	for i, name := range names {
		pools[i] = api.StoragePool{Name: name, Driver: "dir"}
	}

	return pools, nil
}

func (s *Server) GetStoragePoolVolumeSnapshots(_, _, name string) ([]api.StorageVolumeSnapshot, error) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	return slices.Clone(s.VolumeSnapshots[name]), nil
}

// RenameStoragePoolVolumeSnapshot renames the volume's snapshot in what
// the listing returns.
func (s *Server) RenameStoragePoolVolumeSnapshot(_, _, volume, snapshot string, renamed api.StorageVolumeSnapshotPost) (incus.Operation, error) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	snapshots := slices.Clone(s.VolumeSnapshots[volume])
	for i := range snapshots {
		if snapshots[i].Name == snapshot {
			snapshots[i].Name = renamed.Name
			s.VolumeSnapshots[volume] = snapshots

			return doneOperation{}, nil
		}
	}

	return nil, api.StatusErrorf(http.StatusNotFound, "Snapshot not found")
}

func (s *Server) GetStoragePoolResources(pool string) (*api.ResourcesStoragePool, error) {
	space, ok := s.PoolSpace[pool]
	if !ok {
		return nil, api.StatusErrorf(404, "Storage pool not found")
	}

	return &api.ResourcesStoragePool{Space: space}, nil
}

// GetStoragePoolVolumeState answers from VolumeUsage, by volume name; a
// volume missing from it has no usage, as on a dir pool without quotas.
func (s *Server) GetStoragePoolVolumeState(_, _, name string) (*api.StorageVolumeState, error) {
	usage := &api.StorageVolumeStateUsage{}
	if used, ok := s.VolumeUsage[name]; ok {
		usage.Used = used
	}

	return &api.StorageVolumeState{Usage: usage}, nil
}

func (s *Server) GetStoragePoolVolumes(pool string) ([]api.StorageVolume, error) {
	return inProject(s.Volumes[pool], s.scope(), func(v api.StorageVolume) string { return v.Project }), nil
}

func (s *Server) GetStoragePoolVolumesAllProjects(pool string) ([]api.StorageVolume, error) {
	return slices.Clone(s.Volumes[pool]), nil
}

func (s *Server) GetInstanceConsoleLog(name string, _ *incus.InstanceConsoleLogArgs) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(s.ConsoleLogs[name])), nil
}

// SetOperations replaces what the operations listings return.
func (s *Server) SetOperations(operations []api.Operation) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.operations = operations
}

// Cancelled is every operation DeleteOperation was asked to cancel.
func (s *Server) Cancelled() []string {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	return slices.Clone(shared.cancelled)
}

// GetOperations is every project's operations: the scope matters to the
// app, which asks, not to what the stand-in answers.
func (s *Server) GetOperations() ([]api.Operation, error) {
	return s.GetOperationsAllProjects()
}

func (s *Server) GetOperationsAllProjects() ([]api.Operation, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	return slices.Clone(shared.operations), nil
}

func (s *Server) DeleteOperation(uuid string) error {
	if err := s.reachable(); err != nil {
		return err
	}

	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.cancelled = append(shared.cancelled, uuid)

	return nil
}

// SetWarnings replaces the warnings.
func (s *Server) SetWarnings(warnings []api.Warning) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.warnings = warnings
}

// GetWarnings is every warning: the stand-in keeps no projects apart.
func (s *Server) GetWarnings() ([]api.Warning, error) {
	if err := s.reachable(); err != nil {
		return nil, err
	}

	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	return slices.Clone(shared.warnings), nil
}

func (s *Server) UpdateWarning(uuid string, warning api.WarningPut, _ string) error {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	for i := range shared.warnings {
		if shared.warnings[i].UUID == uuid {
			shared.warnings[i].Status = warning.Status
			return nil
		}
	}

	return api.StatusErrorf(http.StatusNotFound, "Warning not found")
}

func (s *Server) DeleteWarning(uuid string) error {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	shared.warnings = slices.DeleteFunc(shared.warnings, func(warning api.Warning) bool { return warning.UUID == uuid })

	return nil
}

// doneOperation is an operation that has already succeeded.
type doneOperation struct{ incus.Operation }

func (doneOperation) Wait() error { return nil }

type doneRemoteOperation struct{ incus.RemoteOperation }

func (doneRemoteOperation) Wait() error { return nil }

func (s *Server) GetInstance(name string) (*api.Instance, string, error) {
	instances, err := s.instances()
	if err != nil {
		return nil, "", err
	}

	for _, instance := range instances {
		if instance.Name == name && instance.Project == s.scope() {
			return &instance.Instance, "", nil
		}
	}

	return nil, "", api.StatusErrorf(http.StatusNotFound, "Instance not found")
}

// UpdateInstance takes the instance's description; the rest of put it
// ignores.
func (s *Server) UpdateInstance(name string, put api.InstancePut, _ string) (incus.Operation, error) {
	return s.updateInstance(name, func(instance *api.InstanceFull) { instance.Description = put.Description })
}

// RawQuery takes the one-key config PATCH a compose instance's stop or
// start sends, merging it into the instance's config; any other query it
// refuses.
func (s *Server) RawQuery(method, path string, data any, _ string) (*api.Response, string, error) {
	target, err := url.Parse(path)
	if err != nil {
		return nil, "", err
	}

	name, ok := strings.CutPrefix(target.Path, "/1.0/instances/")
	patch, isPatch := data.(map[string]any)
	config, hasConfig := patch["config"].(map[string]string)

	if method != http.MethodPatch || !ok || !isPatch || !hasConfig {
		return nil, "", api.StatusErrorf(http.StatusNotImplemented, "%s %s not implemented", method, path)
	}

	_, err = s.updateInstance(name, func(instance *api.InstanceFull) {
		instance.Config = maps.Clone(instance.Config)
		instance.ExpandedConfig = maps.Clone(instance.ExpandedConfig)

		if instance.Config == nil {
			instance.Config = map[string]string{}
		}

		if instance.ExpandedConfig == nil {
			instance.ExpandedConfig = map[string]string{}
		}

		maps.Copy(instance.Config, config)
		maps.Copy(instance.ExpandedConfig, config)
	})

	return &api.Response{}, "", err
}

// UpdateInstanceState starts or stops the instance in what the listings
// return; other actions it ignores.
// A clean stop of a frozen instance fails here; incusd's never finishes.
func (s *Server) UpdateInstanceState(name string, state api.InstanceStatePut, _ string) (incus.Operation, error) {
	status := map[string]string{"start": "Running", "stop": "Stopped", "freeze": "Frozen", "unfreeze": "Running"}[state.Action]

	var refused error

	op, err := s.updateInstance(name, func(instance *api.InstanceFull) {
		if state.Action == "stop" && !state.Force && instance.Status == "Frozen" {
			refused = api.StatusErrorf(http.StatusInternalServerError, "a frozen instance takes no clean stop")
			return
		}

		if status != "" {
			instance.Status = status
		}
	})
	if refused != nil {
		return nil, refused
	}

	return op, err
}

// RenameInstanceSnapshot renames the instance's snapshot in what the
// listings return, which name it `<instance>/<snapshot>`.
func (s *Server) RenameInstanceSnapshot(instance, snapshot string, renamed api.InstanceSnapshotPost) (incus.Operation, error) {
	found := false

	op, err := s.updateInstance(instance, func(full *api.InstanceFull) {
		// A copy: the listings handed out share the old one.
		full.Snapshots = slices.Clone(full.Snapshots)

		for i := range full.Snapshots {
			if full.Snapshots[i].Name == instance+"/"+snapshot {
				full.Snapshots[i].Name, found = instance+"/"+renamed.Name, true
			}
		}
	})
	if err == nil && !found {
		return nil, api.StatusErrorf(http.StatusNotFound, "Snapshot not found")
	}

	return op, err
}

// CreateInstanceSnapshot adds the snapshot to what the listings return.
func (s *Server) CreateInstanceSnapshot(instance string, post api.InstanceSnapshotsPost) (incus.Operation, error) {
	return s.updateInstance(instance, func(full *api.InstanceFull) {
		// A copy: the listings handed out share the old one.
		snapshot := api.InstanceSnapshot{Name: instance + "/" + post.Name, CreatedAt: time.Now(), Stateful: post.Stateful}
		if post.ExpiresAt != nil {
			snapshot.ExpiresAt = *post.ExpiresAt
		}
		full.Snapshots = append(slices.Clone(full.Snapshots), snapshot)
	})
}

// RenameInstance renames the instance in what the listings return.
func (s *Server) RenameInstance(name string, instance api.InstancePost) (incus.Operation, error) {
	return s.updateInstance(name, func(renamed *api.InstanceFull) { renamed.Name = instance.Name })
}

// updateInstance applies change to the instance called name in this
// copy's project.
func (s *Server) updateInstance(name string, change func(*api.InstanceFull)) (incus.Operation, error) {
	shared := s.shared()
	shared.mutex.Lock()
	defer shared.mutex.Unlock()

	if !shared.changed {
		shared.instances, shared.changed = slices.Clone(s.Instances), true
	}

	for i := range shared.instances {
		if shared.instances[i].Name == name && shared.instances[i].Project == s.scope() {
			change(&shared.instances[i])
			return doneOperation{}, nil
		}
	}

	return nil, api.StatusErrorf(http.StatusNotFound, "Instance not found")
}
