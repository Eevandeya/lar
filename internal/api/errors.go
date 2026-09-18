package api

type ErrorCode string

const (
	Unauthorized ErrorCode = "unauthorized"

	MissingMachineName   ErrorCode = "missing_machine_name"
	InvalidMachineName   ErrorCode = "invalid_machine_name"
	InterfaceUnavailable ErrorCode = "interface_unavailable"

	ARPProbingFailed ErrorCode = "arp_probing_failed"
	WOLFailed        ErrorCode = "wol_failed"
	SSHFailed        ErrorCode = "ssh_failed"

	WakeNotConfigured     ErrorCode = "wake_not_configured"
	ShutdownNotConfigured ErrorCode = "shutdown_not_configured"
	StatusNotConfigured   ErrorCode = "status_not_configured"
)
