package util

import (
	"crypto/tls"
	"fmt"
	"io/ioutil"
	"net/http"

	"code.cloudfoundry.org/cli/cf/errors"
)

var (
	InvalidUrlError = errors.New("invalid url")
)

type HttpRequest struct {
	url        string
	header     http.Header
	tlsOptions *tls.Config
	e          error
}

func Request(urlComponents ...string) *HttpRequest {
	result := &HttpRequest{header: http.Header{}}

	components := len(urlComponents)
	if urlComponents == nil || components == 0 {
		result.e = InvalidUrlError
		return result
	}

	url := urlComponents[0]
	lenComponent := len(url)
	if lenComponent == 0 {
		result.e = InvalidUrlError
		return result
	}
	if url[lenComponent-1] == '/' {
		url = url[:lenComponent-1]
	}

	for i := 1; i < components; i++ {
		if len(urlComponents[i]) == 0 {
			result.e = InvalidUrlError
			return result
		}
		if urlComponents[i][0] != '/' {
			url = url + "/"
		}
		url = url + urlComponents[i]
	}

	result.url = url
	return result
}

func (r *HttpRequest) WithAuthorization(authorization string) *HttpRequest {
	r.header.Set("Authorization", authorization)
	return r
}

func (r *HttpRequest) WithBearerToken(authorization string) *HttpRequest {
	r.header.Set("Authorization", "Bearer "+authorization)
	return r
}

func (r *HttpRequest) Accepting(mimeType string) *HttpRequest {
	r.header.Set("Accept", mimeType)
	return r
}

func (r *HttpRequest) Sending(mimeType string) *HttpRequest {
	r.header.Set("Content-type", mimeType)
	return r
}

func (r *HttpRequest) WithHeader(key, value string) *HttpRequest {
	r.header.Set(key, value)
	return r
}

func (r *HttpRequest) IgnoringSsl() *HttpRequest {
	r.transport().InsecureSkipVerify = true
	return r
}

func (r *HttpRequest) Get() ([]byte, error) {
	response, e := r.GetResponse()
	if e != nil {
		return nil, e
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusBadRequest {
		fmt.Println(response)
		return nil, errors.New("failed request")
	}

	body, e := ioutil.ReadAll(response.Body)
	if e != nil {
		return nil, e
	}
	return body, nil
}

func (r *HttpRequest) GetResponse() (*http.Response, error) {
	if r.e != nil {
		return nil, r.e
	}

	request, e := http.NewRequest(http.MethodGet, r.url, nil)
	if e != nil {
		return nil, e
	}

	client := http.Client{}
	if r.tlsOptions != nil {
		client.Transport = &http.Transport{TLSClientConfig: r.tlsOptions}
	}

	request.Header = r.header
	response, e := client.Do(request)
	if e != nil {
		return nil, e
	}

	return response, nil
}

func (r *HttpRequest) transport() *tls.Config {
	if r.tlsOptions == nil {
		r.tlsOptions = &tls.Config{}
	}
	return r.tlsOptions
}
