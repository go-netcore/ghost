// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"io"
	"os"
	"sync"
)

var logoOnce sync.Once

// PrintLogo writes the framework banner once for the lifetime of the process.
func PrintLogo() {
	logoOnce.Do(func() {
		_ = writeLogo(os.Stdout)
	})
}

func writeLogo(writer io.Writer) error {
	_, err := io.WriteString(writer, frameworkLogo)
	return err
}

const frameworkLogo = "\n\x1b[1;40;33m" +
	" @@@@@@@@   @@@@@@@              @@@   @@@  @@@@@@@@  @@@@@@@   @@@@@@@   @@@@@@@   @@@@@@@   @@@@@@@@\n" +
	"@@@@@@@@@  @@@@@@@@@             @@@@  @@@  @@@@@@@@  @@@@@@@  @@@@@@@@  @@@@@@@@@  @@@@@@@@  @@@@@@@@\n" +
	"!@@        @@!   @@@             @@!@  !@@  @@!         @@!    !@@       @@!   @@@  @@!  @@@  @@!\n" +
	"!@!        !@!   @!@             !@!!@ !@!  !@!         !@!    !@!       !@!   @!@  !@!  @!@  !@!\n" +
	"!@! @!@!@  @!@   !@!  @!@!@!@!@  @!@  @!@!  @!!!:!      @!!    !@!       @!@   !@!  @!@!!@!   @!!!:!\n" +
	"!!! !!@!!  !@!   !!!  !!!@!@!!!  !@!   @!!  !!!!!:      !!!    !!!       !@!   !!!  !!@!@!    !!!!!:\n" +
	":!!   !!:  !!:   !!!             !!:   !@!  !!:         !!:    :!!       !!:   !!!  !!: :!!   !!:\n" +
	":!:   !::  :!:   !:!             :!:   !:!  :!:         :!:    :!:       :!:   !:!  :!:  !:!  :!:\n" +
	" ::: ::::  ::::: : :              ::    ::   :: ::::     ::     ::: :::  :::: : ::  ::   :::   :: ::::\n" +
	" :: :: :    : :  :               ::     :   : :: ::      :      :: :: :   : :   :    :   : :  : :: ::" +
	"\x1b[0m\n\n"
