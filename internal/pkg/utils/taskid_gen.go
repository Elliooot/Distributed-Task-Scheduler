package utils

import "github.com/bwmarrin/snowflake"

var node *snowflake.Node

func InitSnowflake(machineID int64) {
	node, _ = snowflake.NewNode(machineID)
}

func GenerateTaskID() string {
	return node.Generate().String()
}
