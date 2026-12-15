// free signals: https://194-242-56-10.sslip.io/m/gh
package localapp

import "errors"

// RestartExitCode tells the desktop supervisor to start a fresh native process.
const RestartExitCode = 75

var ErrRestart = errors.New("desktop node restart requested")
