package stats

import "time"

type (
	Page    string
	Action  string
	Outcome string
	Problem string
)

const (
	Screens    Page = "screens"
	Connection Page = "connection"
	Settings   Page = "settings"
	Privacy    Page = "privacy"
	Diagnosis  Page = "diagnostics"
	About      Page = "about"
	Files      Page = "files"

	MachineAdded   Action = "machine_added"
	MachineDeleted Action = "machine_deleted"
	FilesSent      Action = "files_sent"
	FilesPasted    Action = "files_pasted"
	Paused         Action = "paused"
	RoleChanged    Action = "role_changed"
	Updated        Action = "updated"

	Done      Outcome = "done"
	Failed    Outcome = "failed"
	Cancelled Outcome = "cancelled"

	NoServer       Problem = "no_server"
	ManyServers    Problem = "many_servers"
	ServerSilent   Problem = "server_silent"
	WrongSecret    Problem = "wrong_secret"
	OtherVersion   Problem = "other_version"
	NotAccepted    Problem = "not_accepted"
	Stopped        Problem = "stopped"
	UpdateFailed   Problem = "update_failed"
	SettingsFailed Problem = "settings_failed"
)

type Event struct {
	At      time.Time
	Session string
	Name    string
	Details map[string]string
}
