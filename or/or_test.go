package or

import (
	"testing"
	"time"
)

func TestOr(t *testing.T) {
	t.Run("returns nil for zero channels", func(t *testing.T) {
		result := Or()
		if result != nil {
			t.Error("Expected nil for zero channels")
		}
	})

	t.Run("returns same channel for single channel", func(t *testing.T) {
		ch := make(chan any)
		result := Or(ch)
		if result != ch {
			t.Error("Expected same channel to be returned")
		}
	})

	t.Run("closes when any channel closes - table driven", func(t *testing.T) {
		tests := []struct {
			name         string
			channelCount int
			closeIndex   int
			timeoutMs    int
		}{
			{
				name:         "two channels - first closes",
				channelCount: 2,
				closeIndex:   0,
				timeoutMs:    100,
			},
			{
				name:         "two channels - second closes",
				channelCount: 2,
				closeIndex:   1,
				timeoutMs:    100,
			},
			{
				name:         "three channels - first closes",
				channelCount: 3,
				closeIndex:   0,
				timeoutMs:    100,
			},
			{
				name:         "three channels - middle closes",
				channelCount: 3,
				closeIndex:   1,
				timeoutMs:    100,
			},
			{
				name:         "three channels - last closes",
				channelCount: 3,
				closeIndex:   2,
				timeoutMs:    100,
			},
			{
				name:         "five channels - third closes",
				channelCount: 5,
				closeIndex:   2,
				timeoutMs:    100,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				channels := make([]chan any, tt.channelCount)
				chanInterfaces := make([]<-chan any, tt.channelCount)
				for i := 0; i < tt.channelCount; i++ {
					channels[i] = make(chan any)
					chanInterfaces[i] = channels[i]
				}

				result := Or(chanInterfaces...)

				close(channels[tt.closeIndex])

				select {
				case <-result:
				case <-time.After(time.Duration(tt.timeoutMs) * time.Millisecond):
					t.Errorf("Expected result channel to close when channel %d closed, but it didn't within %dms",
						tt.closeIndex, tt.timeoutMs)
				}

				for i, ch := range channels {
					if i != tt.closeIndex {
						close(ch)
					}
				}
			})
		}
	})
}
