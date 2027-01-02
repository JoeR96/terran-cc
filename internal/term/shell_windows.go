package term

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/UserExistsError/conpty"
	"golang.org/x/sys/windows"
)

var setConsoleCtrlHandler = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleCtrlHandler")

// allowCtrlC clears this process's "ignore Ctrl+C" flag. Starting tccd in a
// new process group sets it and every child inherits it, so without this
// Ctrl+C would not stop a command in the shell.
func allowCtrlC() { setConsoleCtrlHandler.Call(0, 0) }

// shellArgs is how the shell is started. Tests change it, so that they don't
// load the user's profile or write to their command history.
var shellArgs = "-NoLogo"

// ShellStarter runs PowerShell in the user's home folder: PowerShell 7 when
// it is installed, else the one that comes with Windows.
func ShellStarter() Starter {
	return func(cols, rows int, again bool) (Proc, error) {
		exe, err := exec.LookPath("pwsh.exe")
		if err != nil {
			if exe, err = exec.LookPath("powershell.exe"); err != nil {
				return nil, fmt.Errorf("can't find PowerShell: %v", err)
			}
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		allowCtrlC()
		return conpty.Start(fmt.Sprintf("%q %s", exe, shellArgs), conpty.ConPtyDimensions(cols, rows), conpty.ConPtyWorkDir(home), conpty.ConPtyEnv(cleanEnv(os.Environ())))
	}
}
