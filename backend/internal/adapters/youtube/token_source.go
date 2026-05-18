package youtube

import "golang.org/x/oauth2"

type StaticTokenSource struct {
	AccessToken string
}

func (s StaticTokenSource) Token() (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: s.AccessToken}, nil
}
