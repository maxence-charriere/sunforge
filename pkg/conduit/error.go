package conduit

import (
	"fmt"
	"net/http"

	"github.com/maxence-charriere/go-app/v11/pkg/errors"
)

// InvalidField returns an error for an invalid or missing field.
func InvalidField() errors.Error {
	return errors.New("invalid field")
}

// HTTPCode returns the HTTP status code associated with the error. It falls
// back to http.StatusInternalServerError if no code is set.
func HTTPCode(err error) int {
	if code, ok := errors.Tag(err, "code").(int); ok {
		return code
	}
	return http.StatusInternalServerError
}

// HTTPStatus returns the error's HTTP code and standard status text, such as
// "404 Not Found". It uses HTTPCode to determine the code, defaulting to
// "500 Internal Server Error" if the "code" tag is absent or is not an int.
// For unrecognized codes, the status text is empty, leaving a trailing space.
func HTTPStatus(err error) string {
	code := HTTPCode(err)
	return fmt.Sprintf("%d %s", code, http.StatusText(code))
}
