//go:build !linux && !darwin

package trash

import "runtime"

// trashPlatform: plataformas sem lixeira do sistema implementada retornam
// erro — o executor usa a lixeira local, nunca exclui à força.
func trashPlatform(path string) error {
	return &Error{Reason: "lixeira do sistema não implementada para " + runtime.GOOS}
}
