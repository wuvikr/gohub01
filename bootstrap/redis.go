package bootstrap

import (
	"fmt"

	"github.com/wuvikr/gohub01/pkg/config"
	"github.com/wuvikr/gohub01/pkg/redis"
)

func SetupRedis() {
	redis.ConnectRedis(
		fmt.Sprintf("%s:%s",
			config.MustGet[string]("redis.host"),
			config.MustGet[string]("redis.port"),
		),
		config.GetWithDefault("redis.username", ""),
		config.GetWithDefault("redis.password", ""),
		config.GetWithDefault("redis.db", 0),
	)
}
