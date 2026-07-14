package parser

import (
	"errors"
	"redis/internal/command"
	"strings"
)

func Parse(input string) (command.Command,error){
	
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return command.Command{}, errors.New("empty command")
	}
	cmd := command.Command{
		Name: fields[0],
		Args: fields[1:],
	}

	return cmd,nil



}
