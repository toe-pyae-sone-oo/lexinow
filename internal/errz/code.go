//go:generate go-enum -f=$GOFILE --marshal --noprefix --nocase
package errz

/*
Code x ENUM(
SYSTEM
PARAM
PANIC
)
*/
type Code int32
