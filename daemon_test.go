package daemon

import (
	"runtime"
	"testing"
)

func Test_StartDaemonProcess(t *testing.T) {
	switch runtime.GOOS {
	case "windows":
		err := StartProcess("notepad.exe", nil, nil)
		if err != nil {
			t.Fatal(err)
		}

	case "linux":
		err := StartProcess("gedit", nil, nil)
		if err != nil {
			t.Fatal(err)
		}

	case "darwin":
		err := StartProcess("open", []string{"."}, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
}
