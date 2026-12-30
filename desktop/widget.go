package main

// wantsWidget reports whether a launch asked for just the side widget
// (tcc-desktop --widget).
func wantsWidget(args []string) bool {
	for _, a := range args {
		if a == "--widget" || a == "-widget" {
			return true
		}
	}
	return false
}

// widgetOnly picks the side widget out of the saved windows, or a new one if
// none was saved. The rest are held until the dashboard is asked for.
func widgetOnly(saved []winState) (side winState, held []winState) {
	side = winState{Kind: "side"}
	for _, st := range saved {
		if st.Kind == "side" {
			side = st
		} else {
			held = append(held, st)
		}
	}
	return side, held
}
