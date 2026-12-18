package errcode

//go:generate go tool stringer -type=ErrCode

type ErrCode uint32

const (
	EInternal ErrCode = iota
	EConfigLoadFailed
	EConfigInvalid
	EServerListenFailed
	EServerShutdownFailed
	EWebInitFailed
	EStoreOpenFailed
	EStoreMigrateFailed
	EStoreQueryFailed
	ENotFound
	EConflict
	ERateLimitInvalid
)

func (ec ErrCode) ErrorCode() uint32 {
	return uint32(ec)
}
