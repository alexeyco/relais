package files

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/domain"
)

func lockOrigin(root string, origin domain.Origin) (*os.File, error) {
	directory := filepath.Join(root, fmt.Sprintf("relais-origin-locks-%d", os.Getuid()))

	err := os.MkdirAll(directory, 0700)
	if err != nil {
		return nil, fmt.Errorf("create origin lock directory: %w", err)
	}

	key := sha256.Sum256([]byte(origin.SessionID + "\x00" + origin.BlockID))
	path := filepath.Join(directory, fmt.Sprintf("%x.lock", key))

	// The lock file stays in place so every launcher locks the same inode.
	//nolint:gosec // The path is derived from the temporary root and an encoded origin digest.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("open origin lock: %w", err)
	}

	err = tryLock(file, application.ErrReviewOpen)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func tryLock(file *os.File, busy error) error {
	err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return errors.Join(busy, file.Close())
	}

	if err != nil {
		return errors.Join(fmt.Errorf("lock review: %w", err), file.Close())
	}

	return nil
}
