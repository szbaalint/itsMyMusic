package organizer

type DownloadResult struct {
	ID                  int
	Availability, Error string
}

func (c *Catalog) DownloadFiles(ids []int, workers int, progress func(int)) []DownloadResult {
	return downloadBatch(ids, workers, c.Download, progress)
}

// A failed transfer does not cancel the rest.
func downloadBatch(ids []int, workers int, download func(int) (string, error), progress func(int)) []DownloadResult {
	completed := runWorkers(ids, workers, func(id int) DownloadResult {
		state, err := download(id)
		result := DownloadResult{ID: id, Availability: state}
		if err != nil {
			result.Error = err.Error()
		}
		return result
	})
	results := make([]DownloadResult, len(ids))
	for i := range results {
		results[i] = <-completed
		progress(i + 1)
	}
	return results
}

// Callers consume exactly one result per input. Only the coordinator updates the view.
func runWorkers[T, R any](items []T, workers int, process func(T) R) <-chan R {
	jobs := make(chan T, len(items))
	for _, item := range items {
		jobs <- item
	}
	close(jobs)
	completed := make(chan R)
	for range min(max(1, workers), len(items)) {
		go func() {
			for item := range jobs {
				completed <- process(item)
			}
		}()
	}
	return completed
}
