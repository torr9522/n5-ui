package job

import (
	"context"
	"sync/atomic"

	"x-ui/web/service"
)

type SocksNATRelayJob struct {
	ctx     context.Context
	running atomic.Bool
}

func NewSocksNATRelayJob(ctx context.Context) *SocksNATRelayJob {
	if ctx == nil {
		ctx = context.Background()
	}
	return &SocksNATRelayJob{ctx: ctx}
}

func (j *SocksNATRelayJob) Run() {
	if j.ctx.Err() != nil {
		return
	}
	if !j.running.CompareAndSwap(false, true) {
		return
	}
	defer j.running.Store(false)
	service.CheckAutoNATUDPRelay(j.ctx)
}
