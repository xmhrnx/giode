package app

import "github.com/xmhrnx/giode/v2/internal/platform/signin"

func init() { browserRedirect = signin.RedirectURL }
