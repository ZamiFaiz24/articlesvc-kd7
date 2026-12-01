package model

import "testing"

func TestCreateArticleRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		request CreateArticleRequest
		wantErr bool
	}{
		{
			name: "valid request",
			request: CreateArticleRequest{
				AuthorID: "author-001",
				Title:    "Pertanian Berkelanjutan",
				Body:     "Pembahasan mengenai pertanian.",
			},
			wantErr: false,
		},
		{
			name: "missing author ID",
			request: CreateArticleRequest{
				Title: "Judul Artikel",
				Body:  "Isi artikel.",
			},
			wantErr: true,
		},
		{
			name: "missing title",
			request: CreateArticleRequest{
				AuthorID: "author-001",
				Body:     "Isi artikel.",
			},
			wantErr: true,
		},
		{
			name: "missing body",
			request: CreateArticleRequest{
				AuthorID: "author-001",
				Title:    "Judul Artikel",
			},
			wantErr: true,
		},
		{
			name: "whitespace title",
			request: CreateArticleRequest{
				AuthorID: "author-001",
				Title:    "   ",
				Body:     "Isi artikel.",
			},
			wantErr: true,
		},
		{
			name: "whitespace body",
			request: CreateArticleRequest{
				AuthorID: "author-001",
				Title:    "Judul Artikel",
				Body:     "   ",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
