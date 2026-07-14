package executor

import "redis/internal/command"

func Execute(cmd command.Command) string{
	switch cmd.Name {

	case "PING":
		return "PONG"
	default:
		return "ERR unknown command"
	}

}