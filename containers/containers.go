package containers

type Container interface {
	Exec(cmd string, args ...string) (string, error)
	Close() error
}
