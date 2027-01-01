package commands

import (
	"cmp"
	"slices"
	"sync"

	"github.com/lxc/incus/v7/shared/api"
)

// StoragePool is one storage pool on the daemon, with its space usage when
// the pool's driver reports it.
type StoragePool struct {
	Pool  api.StoragePool
	Space *api.ResourcesStoragePoolSpace
}

// GetStoragePools lists every storage pool on the server (as `incus storage
// list` does), enriched with each pool's space usage.
func (c *IncusCommand) GetStoragePools() ([]*StoragePool, error) {
	client := c.unscopedClient()

	apiPools, err := client.GetStoragePools()
	c.NoteError(err)
	if err != nil {
		return nil, err
	}

	slices.SortFunc(apiPools, func(a, b api.StoragePool) int {
		return cmp.Compare(a.Name, b.Name)
	})

	pools := make([]*StoragePool, len(apiPools))
	var wait sync.WaitGroup
	slots := make(chan struct{}, requestsInFlight)

	for i := range apiPools {
		p := &StoragePool{Pool: apiPools[i]}
		pools[i] = p

		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()

			if res, err := client.GetStoragePoolResources(p.Pool.Name); err == nil {
				p.Space = &res.Space
			}
		})
	}

	wait.Wait()

	return pools, nil
}
