package internal

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"github.com/yorukot/superfile/src/internal/common"
)

func TestSuspendKey(t *testing.T) {
	m := defaultTestModel(t.TempDir())
	m.firstUse = false
	// Must work even while a text input is focused
	m.getFocusedFilePanel().SearchBar.Focus()

	cmd := m.handleKeyInput(tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})

	assert.Equal(t, []string{"ctrl+z", ""}, common.Hotkeys.Suspend)
	assert.NotNil(t, cmd)
	assert.IsType(t, tea.SuspendMsg{}, cmd())
}
