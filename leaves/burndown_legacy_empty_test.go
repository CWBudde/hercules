package leaves

import (
	"bytes"
	"testing"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/require"

	"github.com/cwbudde/hercules/internal/linehistory"
	items "github.com/cwbudde/hercules/internal/plumbing"
	"github.com/cwbudde/hercules/internal/plumbing/identity"
)

func TestLegacyBurndownAllPathsExcluded(t *testing.T) {
	bd := LegacyBurndownAnalysis{Granularity: 7, Sampling: 1, TrackFiles: true}
	require.NoError(t, bd.Configure(map[string]any{
		linehistory.ConfigLinesExcludePaths:             []string{"*.go"},
		ConfigBurndownTrackPeople:                       true,
		identity.FactIdentityDetectorReversedPeopleDict: []string{"author"},
	}))
	require.NoError(t, bd.Initialize(nil))

	_, err := bd.Consume(map[string]any{
		identity.DependencyAuthor: 0,
		items.DependencyTick:      0,
		items.DependencyBlobCache: map[plumbing.Hash]*items.CachedBlob{},
		items.DependencyTreeChanges: object.Changes{
			&object.Change{To: object.ChangeEntry{Name: "main.go"}},
		},
		items.DependencyFileDiff: map[string]items.FileDiffData{},
	})
	require.NoError(t, err)

	result, ok := bd.Finalize().(BurndownResult)
	require.True(t, ok)
	require.Empty(t, result.GlobalHistory)
	require.Empty(t, result.FileHistories)
	require.Empty(t, result.PeopleHistories)
	require.Equal(t, 7, result.granularity)
	require.Equal(t, 1, result.sampling)

	var yamlOutput, protobufOutput bytes.Buffer
	require.NoError(t, bd.Serialize(result, false, &yamlOutput))
	require.Contains(t, yamlOutput.String(), `"project": |-`)
	require.NoError(t, bd.Serialize(result, true, &protobufOutput))
	decoded, err := bd.Deserialize(protobufOutput.Bytes())
	require.NoError(t, err)
	roundTrip, ok := decoded.(BurndownResult)
	require.True(t, ok)
	require.Empty(t, roundTrip.GlobalHistory)
	require.Empty(t, roundTrip.PeopleHistories)
}
