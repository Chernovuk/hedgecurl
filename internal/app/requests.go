package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

type response struct {
	resp http.Response
	err  error
}

func requestURL(ctx context.Context, url string) *response {
	resp := response{}
	httpResp, err := http.Get(url)
	select {
	case <-ctx.Done():
		resp.err = fmt.Errorf("%w", ctx.Err())
		return &resp
	default:

		if err != nil {
			resp.err = fmt.Errorf("accessing url \"%s\": %w", url, err)
			return &resp
		}
		resp.resp = *httpResp
		return &resp
	}
}

func printResult(res *response, w io.Writer) error {
	if err := res.resp.Write(w); err != nil {
		return err
	}
	return nil
}
