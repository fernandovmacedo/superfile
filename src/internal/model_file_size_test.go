package internal

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"github.com/yorukot/superfile/src/internal/common"
)

func TestToggleFileSize(t *testing.T) {
	for _, configured := range []int{0, 3} {
		m := defaultTestModel(t.TempDir())
		m.firstUse = false
		original := common.Config.FilePanelExtraColumns
		t.Cleanup(func() { common.Config.FilePanelExtraColumns = original })
		common.Config.FilePanelExtraColumns = configured

		press := func() { m.handleKeyInput(tea.KeyPressMsg{Code: 'i', Text: "i"}) }
		press()
		if configured == 0 {
			assert.Equal(t, 1, common.Config.FilePanelExtraColumns)
			press()
			assert.Equal(t, 0, common.Config.FilePanelExtraColumns)
		} else {
			assert.Equal(t, 0, common.Config.FilePanelExtraColumns)
			press()
			assert.Equal(t, configured, common.Config.FilePanelExtraColumns)
		}
	}
}
