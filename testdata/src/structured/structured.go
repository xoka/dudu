package structured

// TODO(summary: package-level deferral) // want `structured`

const value = 1 // TODO(summary: trailing deferral) // want `structured`

func f() {
	// TODO(summary: implement nested call support) // want `structured`
	// TODO() // want `empty body`
	// TODO(summary: missing close // want `missing closing`
	// TODO: ignored outside all mode
}
