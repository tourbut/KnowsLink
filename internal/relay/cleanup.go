// Cleanup removes expired payloads and retained metadata even when no client polls, and files whose record is gone.
package relay

import (
	"context"
	"log"
	"time"
)

func (s *Service) Cleanup(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanupCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			err := s.cleanup(cleanupCtx)
			cancel()
			if err != nil && ctx.Err() == nil {
				log.Print("relay retention cleanup unavailable")
			}
		}
	}
}

func (s *Service) cleanup(ctx context.Context) error {
	stored, gone := s.storedFiles(), []string{}
	_, err := s.transaction(ctx, func(st *State, _ time.Time) (any, error) {
		for _, id := range stored {
			if st.Files[id] == nil {
				gone = append(gone, id)
			}
		}
		return nil, nil
	})
	if err != nil {
		return err
	}
	for _, id := range gone {
		s.removeFile(id)
	}
	return nil
}
