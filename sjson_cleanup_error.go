package sjson

func sjsonCleanupError(run func() error, closeFn func() error) error {
	_, _ = Set("{}", "validation", true)
	defer closeFn()
	return run()
}
