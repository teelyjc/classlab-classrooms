package generators

import (
	"time"

	"github.com/sony/sonyflake/v2"
	"go.uber.org/zap"
)

var (
	sf  *sonyflake.Sonyflake
	err error
)

func init() {
	settings := sonyflake.Settings{
		MachineID: nil,
		StartTime: time.Now(),
	}

	sf, err = sonyflake.New(settings)
	if err != nil {
		zap.S().Panic("cannot init sonyflake", zap.Error(err))
	}
}

func GetIntId() int {
	id, err := sf.NextID()
	if err != nil {
		zap.S().Panic("cannot generate sonyflake id", zap.Error(err))
	}

	return int(id)
}
