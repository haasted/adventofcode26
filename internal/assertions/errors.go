package assertions

func NoErr(err error) {
	if err != nil {
		panic(err)
	}
}

func True(b bool) {
	if !b {
		panic("assertion failed")
	}
}
