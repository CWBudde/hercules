package leaves

import (
	"testing"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cwbudde/hercules/internal/linehistory"
	items "github.com/cwbudde/hercules/internal/plumbing"
	"github.com/cwbudde/hercules/internal/plumbing/identity"
	"github.com/cwbudde/hercules/internal/test"
)

func TestLegacyBurndownRenameIntoExcludedPath(t *testing.T) {
	const (
		source = "a.go"
		target = "generated/a.go"
		blob   = "c29112dbd697ad9b401333b80c18a63951bc18d9"
	)

	cache := map[plumbing.Hash]*items.CachedBlob{}
	AddHash(t, cache, blob)

	tree, err := test.Repository.TreeObject(plumbing.NewHash("994eac1cd07235bb9815e547a75c84265dea00f5"))
	require.NoError(t, err)

	entry := func(name string) object.ChangeEntry {
		return object.ChangeEntry{
			Name: name,
			Tree: tree,
			TreeEntry: object.TreeEntry{
				Name: name,
				Mode: 0o100644,
				Hash: plumbing.NewHash(blob),
			},
		}
	}

	bd := LegacyBurndownAnalysis{Granularity: 1, Sampling: 1, PeopleNumber: 1, TrackFiles: true}
	require.NoError(t, bd.Configure(map[string]any{
		linehistory.ConfigLinesExcludePaths: []string{"generated/*"},
	}))
	require.NoError(t, bd.Initialize(test.Repository))

	consume := func(tick int, change *object.Change) {
		t.Helper()

		_, err := bd.Consume(map[string]any{
			identity.DependencyAuthor:   0,
			items.DependencyTick:        tick,
			items.DependencyBlobCache:   cache,
			items.DependencyTreeChanges: object.Changes{change},
			items.DependencyFileDiff:    map[string]items.FileDiffData{},
		})
		require.NoError(t, err)
	}

	consume(0, &object.Change{To: entry(source)})
	require.Contains(t, bd.files, source)
	lines := bd.files[source].Len()
	require.Positive(t, lines)

	consume(1, &object.Change{From: entry(source), To: entry(target)})
	assert.Empty(t, bd.files)
	assert.Empty(t, bd.fileHistories)
	assert.Contains(t, bd.deletedFileHistories, source)
	if assert.Contains(t, bd.globalHistory, 1) {
		assert.Equal(t, -int64(lines), bd.globalHistory[1].deltas[0])
	}

	consume(2, &object.Change{To: entry(source)})
	assert.Contains(t, bd.files, source)
	assert.NotContains(t, bd.files, target)
	assert.NotContains(t, bd.deletedFileHistories, source)
	assert.Equal(t, int64(lines), bd.globalHistory[2].deltas[2])
}
