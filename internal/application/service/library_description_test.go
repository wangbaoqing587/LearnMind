package service

import (
	"strings"
	"testing"
)

func TestLibraryDescriptionUpgrade(t *testing.T) {
	t.Setenv("SYSTEM_AES_KEY", "")
	dir := t.TempDir()
	old, err := Open(dir)
	success(t, err)
	old.LocalMail = true
	account, _ := register(t, old, "library-upgrade@example.org")
	library, err := account.SaveLibrary(Library{Name: "原资料库"})
	success(t, err)
	success(t, old.DB.Exec("ALTER TABLE libraries DROP COLUMN description").Error)
	old.Close()
	next, err := Open(dir)
	success(t, err)
	defer next.Close()
	next.LocalMail = true
	account.Store = next
	var saved Library
	success(t, account.Load(library.ID, &saved))
	expect(t, saved.Name == library.Name && saved.Description == "", "existing library changed")
	saved.Description = "  学习笔记  "
	saved, err = account.SaveLibrary(saved)
	success(t, err)
	other, _ := register(t, next, "library-other@example.org")
	_, err = other.SaveLibrary(saved)
	expect(t, err != nil, "other user edited the library")
	saved.Description = strings.Repeat("文", 301)
	_, err = account.SaveLibrary(saved)
	expect(t, err != nil, "invalid description saved")
	var after Library
	success(t, account.Load(library.ID, &after))
	expect(t, after.Description == "学习笔记", "lost description after upgrade")
}
