package source

type Source interface {
	FetchDocs(version string) ([]byte, error)
}
