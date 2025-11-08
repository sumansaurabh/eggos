package kernel

import (
	"os"

	"github.com/icexin/eggos/drivers/clock"
	"github.com/icexin/eggos/kernel/env"
)

// called when go runtime init done
func Init() {
	clockTimeInit()
	idleInit()
	go runTrapThread()
	go runSyscallThread()
	env.SetArgs(append([]string{"eggos"}, env.KernelArgs()...))
	bootstrapDone = true
}

func clockTimeInit() {
	t := clock.ReadCmosTime()
	baseUnixTime = t.Time().Unix()
	clockBaseCounter = counter
}
