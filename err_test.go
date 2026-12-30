package providusbank_test

import (
	"testing"

	"github.com/brokeyourbike/providusbank-api-client-go"
	"github.com/stretchr/testify/assert"
)

func TestErrResponse(t *testing.T) {
	err := providusbank.ErrResponse{Status: 200, Err: "damn!", Message: "oh no"}
	assert.Equal(t, "status: 200 error: damn! msg: oh no", err.Error())
}

func TestUnexpectedResponse(t *testing.T) {
	err := providusbank.UnexpectedResponse{Status: 502, Body: "bad gateway"}
	assert.Equal(t, "Unexpected response from API. Status: 502 Body: bad gateway", err.Error())
}
