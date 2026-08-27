package shared

// Request represents an RPC call: which method to invoke, and its arguments.
type Request struct {
	Method string
	Args []string
}

// Response represents the result of an RPC call: the return value and any error.
type Response struct {
	Result int
	Error string // errorx cant be gob-encoded directly, so we send the message as a string
}