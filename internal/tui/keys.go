package tui

import tea "github.com/charmbracelet/bubbletea"

func isQuit(msg tea.KeyMsg) bool {
	return msg.String() == "q" || msg.String() == "ctrl+c"
}

func isUp(msg tea.KeyMsg) bool {
	return msg.String() == "up" || msg.String() == "k"
}

func isDown(msg tea.KeyMsg) bool {
	return msg.String() == "down" || msg.String() == "j"
}

func isKill(msg tea.KeyMsg) bool {
	return msg.String() == "x" || msg.String() == "enter"
}

func isSearch(msg tea.KeyMsg) bool {
	return msg.String() == "/"
}

func isRefresh(msg tea.KeyMsg) bool {
	return msg.String() == "r"
}

func isEscape(msg tea.KeyMsg) bool {
	return msg.String() == "esc"
}

func isConfirmYes(msg tea.KeyMsg) bool {
	return msg.String() == "y"
}

func isConfirmNo(msg tea.KeyMsg) bool {
	return msg.String() == "n" || msg.String() == "esc"
}
