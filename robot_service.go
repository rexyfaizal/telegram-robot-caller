package main

// Menyimpan daftar master data sub-area sesuai kategori kelompok
var daftarSubArea = map[string][]string{
	"GUDANG": {
		"A11", "A101", "A111", "A121", "A131", "A141", "A21", "A31", "A41", "A51", "A61", "A71", "A81", "A91",
		"B11", "B101", "B111", "B121", "B131", "B141", "B21", "B31", "B41", "B51", "B61", "B71", "B81", "B91",
		"C11", "C101", "C111", "C121", "C131", "C141", "C21", "C31", "C41", "C51", "C61", "C71", "C81", "C91",
		"D11", "D101", "D111", "D121", "D131", "D141", "D21", "D31", "D41", "D51", "D61", "D71", "D81", "D91",
		"GDGAPinggir", "GDGATengah", "GDGAUjung", "GDGGATE1", "GDGGATE2", "GDGGM2Buffer",
	},
	"BUFFER": {
		"BUFGM2Line1", "BUFGM2Line2", "BUFGM2Line3", "BUFGM2Line4", "BUFGM2LINE5", "BUFGM2LINE6",
		"GM2BUFMEJATENGAH", "BUFFGM2LINE7", "BUFFGM2LINE8", "BUFGM2DRYROOM",
		"SBBUFPINGGIR", "SBBUFTENGAH",
		"SBFMGM2", "SBFMORI",
	},
	"CUTTING": {
		"CUTGM1LINE3BIYAH", "CUTGM1Line1", "CUTGM1Line2", "CUTRAKLBUDATI", "CUTRakCut2",
		"CUTSMarketCut1", "CUTTING1", "GM3AdminCutting", "LoadCutting0", "SBGM1CUTRAKLINE6",
	},
	"LINE": {
		"GM1RakGGLineBWidia", "GM2RWIP", "GM3DCPQC", "LINEBRANI", "RAKSEAMSEAL",
		"SBBRONTO", "SBBUF1", "SBGATE1", "SeamSealBlkg",
	},
	"CHARGER": {
		"CHARGEGDG1DockingPoint", "CHARGEGDG2DockingPoint", "CRGBRONTO", "CRGBUF1",
		"CRGGDG1", "CRGREXEL", "CHARGECENTRAL1", "CRGBUFPINGGIR",
	},
	"RUANGAN": {
		"RPakeko", "Robotics", "GM3_RejectRoom", "MikaGM1", "RWIPGM2", "DDPAJUNO",
	},
}

// AmbilSubAreaUnik digunakan untuk membersihkan data jika ada duplikasi
func AmbilSubAreaUnik(area string) []string {
	mentah, ada := daftarSubArea[area]
	if !ada || len(mentah) == 0 {
		return []string{"Belum ada sub area"}
	}

	keys := make(map[string]bool)
	var listUnik []string
	for _, entry := range mentah {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			listUnik = append(listUnik, entry)
		}
	}
	return listUnik
}
