package agents

type DeterministicProvider struct{}

func (DeterministicProvider) Enhance(_ string, source string) (string, error) {
	return source, nil
}
