package dlm

import "errors"

var (
	// ErrLockFailed 获取锁失败
	ErrLockFailed = errors.New("failed to acquire lock")
	// ErrLockNotHeld 锁未被持有
	ErrLockNotHeld = errors.New("lock not held")
	// ErrInvalidToken 无效的锁令牌
	ErrInvalidToken = errors.New("invalid lock token")
	// ErrRefreshFailed 刷新锁失败
	ErrRefreshFailed = errors.New("failed to refresh lock")
	// ErrUnlockFailed 释放锁失败
	ErrUnlockFailed = errors.New("failed to unlock")
)
