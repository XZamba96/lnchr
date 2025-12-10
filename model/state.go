package model

type Page int

const (
	PageProjects Page = iota
	PageAddProject
	PageSearch
)

type State struct {
	Config       Config
	Page         Page
	ProjectIndex int
	MustExit     bool
}

func NewState(config Config, page Page) State {
	return State{
		Config: config,
		Page:   page,
	}
}
