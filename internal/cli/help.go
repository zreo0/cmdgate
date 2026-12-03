package cli

import (
	"fmt"
	"io"
	"strings"
)

// helpTopic 描述一个可执行命令，供总览和子命令帮助共用
type helpTopic struct {
	name    string
	args    string
	summary string
}

// helpGroups 按调用者的任务顺序排列帮助主题
var helpGroups = []struct {
	title  string
	topics []helpTopic
}{
	{"Client commands", []helpTopic{
		{"list", "", "List the actions you may request"},
		{"describe", "<action>", "Show an action's parameters and approval policy"},
		{"run", "[flags] <action> [--key value ...]", "Submit an action and report its state"},
		{"requests", "", "List your 20 most recent requests, newest first"},
		{"status", "[--json] <id>", "Show a request"},
		{"wait", "[--json] [--timeout <duration>] <id>", "Wait for a request to finish (default 5m)"},
		{"cancel", "<id>", "Cancel a request"},
		{"login", "[--ca <file>] <url>", "Connect to a remote server using a token from stdin"},
		{"logout", "", "Forget the remote server"},
		{"whoami", "", "Show how the server identifies you"},
	}},
	{"Developing actions", []helpTopic{
		{"dev run", "[--file p=path] <dir> [--key value ...]", "Run a local action as yourself using your environment for declared secrets"},
	}},
	{"Administration (needs sudo on an installed system)", []helpTopic{
		{"install", "--mode local|server [--listen addr] [--tls-cert file --tls-key file | --insecure] [--no-service]", "Install the binary and configure the service"},
		{"update", "[--version vX.Y.Z]", "Update the installed binary and restart its service"},
		{"uninstall", "[--purge]", "Remove the installation. --purge also deletes its data"},
		{"admin sync", "[--yes] <dir>", "Review and install actions from a directory"},
		{"admin action list", "", "List installed actions"},
		{"admin action show", "<name>", "Show an installed action's definition and hash"},
		{"admin action remove", "<name>", "Remove an installed action"},
		{"admin request list", "", "List requests from all users"},
		{"admin request show", "<id>", "Show a stored request"},
		{"admin approve", "<id>", "Approve a pending request when its channel is unavailable"},
		{"admin deny", "<id>", "Deny a pending request"},
		{"admin audit tail", "[-n <lines>]", "Show the most recent audit entries (default 20)"},
		{"admin prune", "--older <duration>", "Delete finished requests older than e.g. 30d"},
		{"admin export", "[--with-history] <file>", "Export an encrypted backup"},
		{"admin import", "<file>", "Import an encrypted backup"},
		{"admin doctor", "", "Check permissions, actions, secrets and channels"},
		{"secret set", "<NAME>", "Store a secret from stdin"},
		{"secret list", "", "List secret names and the actions that use them"},
		{"secret rm", "<NAME>", "Remove a secret"},
		{"channel add", "<type> [--name <name>]", "Configure an approval channel through the wizard"},
		{"channel list", "", "List approval channels"},
		{"channel remove", "<name>", "Remove an approval channel"},
		{"user add", "<name>", "Issue a token for a new remote user"},
		{"user remove", "<name>", "Revoke a remote user's access"},
		{"user list", "", "List remote users"},
	}},
	{"Other", []helpTopic{
		{"serve", "[--dev]", "Start the server. --dev runs as yourself without user isolation"},
		{"version", "", "Show the binary version"},
		{"help", "[command ...]", "Show help for a command or group"},
	}},
}

const runHelp = `
Options before the action name:
  --json                  Print the request as JSON
  --timeout <duration>    Wait up to this long for an auto action (default 90s)
  --no-wait               Return after submitting
  --file <param>=<path>   Upload a local file as a file parameter

Action parameters follow the action name:
  cmdgate run deploy --env prod --version 1.2.3
  cmdgate run --file changes=./change.sql migrate --env staging
`

// writeHelp 输出总览、命令组或单个命令的帮助，主题不存在时返回 false
func writeHelp(w io.Writer, topic string) bool {
	if topic == "" {
		fmt.Fprintln(w, "cmdgate - a gate between AI agents and privileged commands")
		fmt.Fprintln(w, "\nUsage: cmdgate <command> [arguments]")
		fmt.Fprintln(w, "Use 'cmdgate help <command>' or 'cmdgate <command> --help' for details.")
	}
	found := false
	for _, group := range helpGroups {
		if topic == "" {
			fmt.Fprintf(w, "\n%s:\n", group.title)
		}
		for _, item := range group.topics {
			syntax := strings.TrimSpace(item.name + " " + item.args)
			if item.name == topic {
				fmt.Fprintf(w, "Usage: cmdgate %s\n\n%s\n", syntax, item.summary)
				if topic == "run" {
					fmt.Fprint(w, runHelp)
				}
				return true
			}
			if topic != "" && !strings.HasPrefix(item.name, topic+" ") {
				continue
			}
			if !found && topic != "" {
				fmt.Fprintf(w, "Usage: cmdgate %s <command>\n\n", topic)
			}
			fmt.Fprintf(w, "  %-36s %s\n", syntax, item.summary)
			found = true
		}
	}
	if topic == "" {
		fmt.Fprintln(w, "\nEnvironment:\n  CMDGATE_DATA_DIR                     Data directory (default /opt/cmdgate)")
	}
	return found
}
