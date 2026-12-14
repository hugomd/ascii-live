package frames

var WinUpdate = DefaultFrameType(winUpdateFrames)

var winUpdateFrames = func() []string {
	// Hàm hỗ trợ lặp lại 1 khung hình n lần (10 lần = 700 ms)
	repeat := func(frame string, times int) []string {
		res := make([]string, times)
		for i := range res {
			res[i] = frame
		}
		return res
	}

	makeWindow := func(bar string, pct string) string {
		return "\n" +
			"  +--------------------------------------------------+\n" +
			"  |  Windows Update                                  |\n" +
			"  +--------------------------------------------------+\n" +
			"  |                                                  |\n" +
			"  |   Updating Windows...                            |\n" +
			"  |   Please keep your device on.                    |\n" +
			"  |   This may take a while.                         |\n" +
			"  |                                                  |\n" +
			"  |   [" + bar + "] " + pct + "          |\n" +
			"  |                                                  |\n" +
			"  +--------------------------------------------------+\n"
	}

	var f []string

	// 1% đến 15% (mỗi bước 700 ms = 10 frames)
	steps := []struct {
		bar string
		pct string
	}{
		{"█░░░░░░░░░░░░░░░░░░░░░░░░░░░░░", "  1%"},
		{"██░░░░░░░░░░░░░░░░░░░░░░░░░░░░", "  5%"},
		{"███░░░░░░░░░░░░░░░░░░░░░░░░░░░", " 10%"},
		{"█████░░░░░░░░░░░░░░░░░░░░░░░░░", " 15%"},
		// Nhảy vọt lên 50% (700 ms)
		{"███████████████░░░░░░░░░░░░░░░", " 50%"},
		// Lên 70% (700 ms)
		{"█████████████████████░░░░░░░░░", " 70%"},
	}

	for _, s := range steps {
		f = append(f, repeat(makeWindow(s.bar, s.pct), 10)...)
	}

	// Nhảy vọt lên 100% và đứng yên 3.5 giây (50 frames)
	f100 := makeWindow("██████████████████████████████", "100%")
	f = append(f, repeat(f100, 50)...)

	// Đen màn hình 1.4 giây (20 frames)
	blackScreen := "\n\n\n\n\n\n\n\n\n\n\n\n"
	f = append(f, repeat(blackScreen, 20)...)

	// Hiện Fixing disk, please wait... 3.5 giây (50 frames)
	fixingScreen := "\n" +
		"                                                      \n" +
		"                                                      \n" +
		"                                                      \n" +
		"                                                      \n" +
		"              Fixing disk, please wait...             \n" +
		"                                                      \n" +
		"                                                      \n" +
		"                                                      \n" +
		"                                                      \n" +
		"                                                      \n" +
		"                                                      \n"
	f = append(f, repeat(fixingScreen, 50)...)

	return f
}()
