package uuidx

import "github.com/bwmarrin/snowflake"

func NewSnowFlakeID() (int64, error) {
	nodeID := int64(1)
	node, err := snowflake.NewNode(nodeID)
	if err != nil {
		return 0, err
	}
	id := node.Generate()
	return int64(id), nil
}
