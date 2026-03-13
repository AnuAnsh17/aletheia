package aletheia

type Watcher struct {
	events  chan MisinformationEvent
	handler *Handler
	running bool
}

func NewWatcher(handler *Handler) *Watcher {
	return &Watcher{
		events:  make(chan MisinformationEvent, 100),
		handler: handler,
		running: false,
	}
}

func (w *Watcher) Emit(event MisinformationEvent) {
	if w.running {
		w.events <- event
	}
}

func (w *Watcher) Start() {
	if w.running {
		return
	}
	w.running = true
	go func() {
		for event := range w.events {
			if !w.running {
				break
			}
			classified := Classify(event)
			score, label := Score(classified)
			classified.RiskScore = score
			classified.RiskLabel = label
			w.handler.Handle(classified)
		}
	}()
}

func (w *Watcher) Stop() {
	if !w.running {
		return
	}
	w.running = false
	close(w.events)
}
