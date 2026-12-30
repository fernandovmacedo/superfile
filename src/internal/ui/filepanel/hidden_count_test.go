package filepanel

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yorukot/superfile/src/internal/common"
	"github.com/yorukot/superfile/src/internal/ui/sortmodel"
)

func TestHiddenCountLine(t *testing.T) {
	require.NoError(t, common.PopulateGlobalConfigs())
	render := func(visible, hidden int, showHidden bool, search string) (*Model, string) {
		dir := t.TempDir()
		for i := range visible {
			require.NoError(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%02d", i)), nil, 0o600))
		}
		for i := range hidden {
			require.NoError(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf(".h%02d", i)), nil, 0o600))
		}
		m := New(dir, true, "", sortmodel.SortByName, false)
		m.UpdateDimensions(60, 15)
		m.SearchBar.SetValue(search)
		m.UpdateElementsIfNeeded(true, showHidden)
		return &m, ansi.Strip(m.Render(true))
	}

	_, out := render(2, 3, false, "")
	assert.Contains(t, out, "+3 hidden files")
	_, out = render(0, 1, false, "")
	assert.Contains(t, out, "+1 hidden file (")
	assert.NotContains(t, out, "No such file")
	_, out = render(2, 3, true, "")
	assert.NotContains(t, out, "hidden file")
	_, out = render(2, 0, false, "")
	assert.NotContains(t, out, "hidden file")
	_, out = render(2, 3, false, "f0")
	assert.NotContains(t, out, "hidden file")

	_, out = render(0, 0, false, "")
	assert.Contains(t, out, "Empty folder")
	_, out = render(2, 0, false, "zzz")
	assert.Contains(t, out, "No matches")

	gone, _ := render(0, 0, false, "")
	require.NoError(t, os.Remove(gone.Location))
	gone.UpdateElementsIfNeeded(true, false)
	assert.Contains(t, ansi.Strip(gone.Render(true)), "No such file or directory")

	// The line stays visible in a long list, also when the cursor is at the end
	m, _ := render(40, 3, false, "")
	m.scrollToCursor(39)
	out = ansi.Strip(m.Render(true))
	assert.Contains(t, out, "f39")
	assert.Contains(t, out, "+3 hidden files")
}
