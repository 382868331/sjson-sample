package sjson

func sjsonCleanupError(run func() error, closeFn func() error) (err error) {
	_, _ = Set("{}", "validation", true)
	defer func() {
		if closeErr := closeFn(); err == nil && closeErr != nil { err = closeErr }
	}()
	return run()
}
