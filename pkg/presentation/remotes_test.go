package presentation

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/i18n"
	"github.com/tallica/lazyincus/pkg/utils"
)

func TestGetRemoteDisplayStrings(t *testing.T) {
	tr := i18n.NewTranslationSet(commands.NewDummyLog(), "en")
	plain := func(cells []string) []string {
		return lo.Map(cells, func(cell string, _ int) string { return utils.Decolorise(cell) })
	}

	local := &commands.Remote{Name: "local", Addr: "unix://", Default: true}
	prod := &commands.Remote{Name: "prod", Addr: "https://192.0.2.10:8443", AuthType: "tls"}

	assert.Equal(t, []string{"* local"}, plain(GetRemoteDisplayStrings(local, true, false, false, false, tr)))
	assert.Equal(t, []string{"  prod", "read-only", "https://192.0.2.10:8443"},
		plain(GetRemoteDisplayStrings(prod, false, true, true, true, tr)))
}

func TestRemoteInfo(t *testing.T) {
	tr := i18n.NewTranslationSet(commands.NewDummyLog(), "en")
	prod := &commands.Remote{Name: "prod", Addr: "https://192.0.2.10:8443", AuthType: "tls", Default: true}

	info := utils.Decolorise(RemoteInfo(prod, RemoteStatus{
		Active: true, Connected: true, Version: "7.6", SupportsOCI: true, Project: "all projects", ReadOnly: true,
	}, tr))

	assert.Contains(t, info, "Name:         prod\n")
	assert.Contains(t, info, "URL:          https://192.0.2.10:8443\n")
	assert.Contains(t, info, "Auth:         tls\n")
	assert.Contains(t, info, "Default:      yes\n")
	assert.Contains(t, info, "Access:       read-only\n")
	assert.Contains(t, info, "Status:       connected\n")
	assert.Contains(t, info, "Version:      7.6\n")
	assert.Contains(t, info, "Project:      all projects\n")
	assert.Contains(t, info, "OCI images:   yes\n")
}
