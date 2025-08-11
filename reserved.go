package bgpcommunity

var (
	no_export             []byte = []byte{0xff, 0xff, 0xff, 0x01}
	no_advertise          []byte = []byte{0xff, 0xff, 0xff, 0x02}
	no_export_subconfed   []byte = []byte{0xff, 0xff, 0xff, 0x03}
	no_peer               []byte = []byte{0xff, 0xff, 0xff, 0x04}
	graceful_shutdown     []byte = []byte{0xff, 0xff, 0x00, 0x00}
	accept_own            []byte = []byte{0xff, 0xff, 0x00, 0x01}
	route_filter_xlate_v4 []byte = []byte{0xff, 0xff, 0x00, 0x02}
	route_filter_v4       []byte = []byte{0xff, 0xff, 0x00, 0x03}
	route_filter_xlate_v6 []byte = []byte{0xff, 0xff, 0x00, 0x04}
	route_filter_v6       []byte = []byte{0xff, 0xff, 0x00, 0x05}
	llgr_stale            []byte = []byte{0xff, 0xff, 0x00, 0x06}
	no_llgr               []byte = []byte{0xff, 0xff, 0x00, 0x07}
	accept_own_nh         []byte = []byte{0xff, 0xff, 0x00, 0x08}
	standby_pe            []byte = []byte{0xff, 0xff, 0x00, 0x09}
	blackhole             []byte = []byte{0xff, 0xff, 0x02, 0x9a}

	reserved = [][]byte{
		no_export,
		no_advertise,
		no_export_subconfed,
		no_peer,
		graceful_shutdown,
		accept_own,
		route_filter_v4,
		route_filter_v6,
		route_filter_xlate_v4,
		route_filter_xlate_v6,
		llgr_stale,
		no_llgr,
		accept_own_nh,
		standby_pe,
		blackhole,
	}
)
