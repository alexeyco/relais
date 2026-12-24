package zed

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"time"
)

const fullscreenScript = `on run argv
    set targetPID to (item 1 of argv) as integer
    tell application "System Events"
        repeat 100 times
            if exists (first application process whose unix id is targetPID) then
                tell (first application process whose unix id is targetPID)
                    if exists window 1 then
                        set value of attribute "AXFullScreen" of window 1 to true
                        return
                    end if
                end tell
            end if
            delay 0.1
        end repeat
        error "Zed window did not appear"
    end tell
end run`

func enterFullscreen(ctx context.Context, pid int) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	//nolint:gosec // The constant script receives only the launched process ID.
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", fullscreenScript, strconv.Itoa(pid))

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("fullscreen: %s: %w", output, err)
	}

	return nil
}
