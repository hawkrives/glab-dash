package config

import (
	"strings"
)

func TruncateCommand(cmd string) string {
	cmd = strings.ReplaceAll(cmd, "\n", "")
	if len(cmd) > 30 {
		return cmd[:30] + "..."
	}
	return cmd
}
