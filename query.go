package main

import (
	"context"
	"reflect"
)

// queryGitHub zeroes q before running the query.
//
// The query structs are package-level variables that are reused between
// calls (repo is called once per template entry, recentReleases loops over
// all contributed repositories, recentStars paginates). The GraphQL decoder
// leaves a field untouched when the API returns null, so without the reset a
// null value, for example a repository without a description, would keep
// the value from the previous call.
func queryGitHub(q interface{}, variables map[string]interface{}) error {
	reflect.ValueOf(q).Elem().SetZero()
	return gitHubClient.Query(context.Background(), q, variables)
}
