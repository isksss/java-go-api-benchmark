package std

import (
	"context"
	"net/http"
)

func contextWith(r *http.Request, st *state) context.Context {
	return context.WithValue(r.Context(), stateKey{}, st)
}

func stateOf(r *http.Request) *state {
	if st, ok := r.Context().Value(stateKey{}).(*state); ok {
		return st
	}
	return &state{}
}
