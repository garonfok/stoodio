package settings

import "errors"

// errNeverSaved stays inside this module, because there are always settings to use
var errNeverSaved = errors.New("settings were never saved")
