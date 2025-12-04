package daemon

type ProcAttr struct {
	Dir string
	Env []string
}

func StartProcess(name string, args []string, attr *ProcAttr) error {
	return startDaemonProcess(name, args, attr)
}
