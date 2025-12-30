package or

func Or(channels ...<-chan interface{}) <-chan interface{} {
	switch len(channels) {
	case 0:
		done := make(chan interface{})
		close(done)
		return done
	case 1:
		return channels[0]
	case 2:
		orDone := make(chan interface{})
		go func() {
			defer close(orDone)
			select {
			case <-channels[0]:
			case <-channels[1]:
			}
		}()
		return orDone
	default:
		orDone := make(chan interface{})
		go func() {
			defer close(orDone)
			select {
			case <-channels[0]:
			case <-channels[1]:
			case <-Or(channels[2:]...):
			}
		}()
		return orDone
	}
}

