package kernel

type Cleanupper interface {
	Cleanup(*Context, Task, Status) error
}
