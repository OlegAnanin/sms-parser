package adapters

import (
	"log"
	"sync/atomic"
)

type Audit struct{ Logger *log.Logger }

func (a Audit) Record(operation string) error { return a.Logger.Output(1, "operation="+operation) }

type Metrics struct{ Total atomic.Uint64 }

func (m *Metrics) Count() { m.Total.Add(1) }
