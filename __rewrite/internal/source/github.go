package source

type SourceGithub struct {
	Repo, DocsPath string
}

func (s SourceGithub) FetchDocs(version string) ([]byte, error) {
	return []byte{}, nil
}
