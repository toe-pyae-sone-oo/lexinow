//go:generate go-enum -f=$GOFILE --marshal --noprefix --lower --nocase
package errz

/*
Code x ENUM(
SYSTEM
PARAM
)
*/
type Code int32
