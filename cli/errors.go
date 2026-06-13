package cli

import (
	"errors"

	"github.com/tamnd/dblp-cli/dblp"
)

func isNotFound(err error) bool {
	return errors.Is(err, dblp.ErrNotFound)
}
