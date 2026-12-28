package ui

import "golang.org/x/mod/semver"

// cutieRepo is where cutie's releases are published.
const cutieRepo = "rohansharmasitoula/cutie"

// newerRelease reports whether release tag is newer than this build's version. Builds
// without a version (go build in a checkout without VCS info) never see a notice.
func newerRelease(current, tag string) bool {
	cur, latest := withV(current), withV(tag)
	return semver.IsValid(cur) && semver.IsValid(latest) && semver.Compare(latest, cur) > 0
}

// withV adds the v that release builds' versions (0.2.0) lack and Go's (v0.2.0) have.
func withV(v string) string {
	if v != "" && v[0] != 'v' {
		return "v" + v
	}
	return v
}

// updateCommand is what c copies to update this build: the download page for release
// binaries, the go install command for everything else.
func updateCommand(releaseBuild bool) string {
	if releaseBuild {
		return "https://github.com/" + cutieRepo + "/releases/latest"
	}
	return "go install github.com/" + cutieRepo + "@latest"
}

// updateHint says how to update this build.
func updateHint(releaseBuild bool) string {
	if releaseBuild {
		return "download it from " + updateCommand(releaseBuild)
	}
	return updateCommand(releaseBuild)
}

// updateLines is the notice on top of the help; clicking it copies the update command.
func (m model) updateLines() []string {
	if m.latest == "" {
		return nil
	}
	return []string{
		good.Bold(true).Render("⬆ cutie "+m.latest+" is out") + dim.Render(" · c or a click copies:"),
		"  " + updateHint(m.cfg.ReleaseBuild),
	}
}

// updateAt reports whether the help's update notice is at x, y.
func (m model) updateAt(x, y int) bool {
	if !m.help || !m.detailContains(x, y) {
		return false
	}
	i := m.detailLine(y)
	return i >= 0 && i < len(m.updateLines())
}

// copyUpdate copies how to update, once a newer cutie is out. The mouse belongs to cutie,
// so the terminal cannot select the text.
func (m *model) copyUpdate() {
	if m.latest != "" {
		m.copyText(updateCommand(m.cfg.ReleaseBuild))
	}
}

func (m *model) copyText(text string) {
	if err := m.be.Copy(text); err != nil {
		m.setStatus("copy failed: "+err.Error(), true)
		return
	}
	m.setStatus("Copied "+text, false)
}
