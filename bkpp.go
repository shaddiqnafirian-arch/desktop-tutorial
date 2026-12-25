package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

const fileData = "data_beasiswa.json"

type Kandidat struct {
	ID         int     `json:"id"`
	Nama       string  `json:"nama"`
	Penghasilan float64 `json:"penghasilan"`
	IPK        float64 `json:"ipk"`
	Prestasi   int     `json:"prestasi"`
	Tanggungan int     `json:"tanggungan"`
}

type HasilRanking struct {
	Kandidat
	Skor   float64
	Status string
}

var bobot = map[string]float64{
	"penghasilan": 0.35, // Cost (makin kecil makin prioritas)
	"ipk":         0.30, // Benefit (makin besar makin baik)
	"prestasi":    0.20, // Benefit
	"tanggungan":  0.15, // Benefit
}

func dataAwal() []Kandidat {
	return []Kandidat{
		{ID: 1, Nama: "Alya Putri", Penghasilan: 2000000, IPK: 3.80, Prestasi: 4, Tanggungan: 3},
		{ID: 2, Nama: "Dimas Pratama", Penghasilan: 4500000, IPK: 3.55, Prestasi: 5, Tanggungan: 2},
		{ID: 3, Nama: "Siti Rahma", Penghasilan: 1500000, IPK: 3.40, Prestasi: 2, Tanggungan: 4},
	}
}

func muatData() ([]Kandidat, error) {
	if _, err := os.Stat(fileData); os.IsNotExist(err) {
		awal := dataAwal()
		if err := simpanData(awal); err != nil {
			return nil, err
		}
		return awal, nil
	}

	raw, err := os.ReadFile(fileData)
	if err != nil {
		return nil, err
	}

	var data []Kandidat
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return data, nil
}

func simpanData(data []Kandidat) error {
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fileData, raw, 0644)
}

func tentukanStatus(skor float64) string {
	if skor >= 0.75 {
		return "Layak"
	}
	if skor >= 0.60 {
		return "Dipertimbangkan"
	}
	return "Belum Layak"
}

func formatRupiah(angka float64) string {
	val := int64(angka)
	s := strconv.FormatInt(val, 10)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return "Rp " + strings.Join(parts, ".")
}

func hitungRanking(data []Kandidat) []HasilRanking {
	if len(data) == 0 {
		return nil
	}

	minPenghasilan := data[0].Penghasilan
	maxIPK := data[0].IPK
	maxPrestasi := data[0].Prestasi
	maxTanggungan := data[0].Tanggungan

	for _, d := range data[1:] {
		if d.Penghasilan < minPenghasilan {
			minPenghasilan = d.Penghasilan
		}
		if d.IPK > maxIPK {
			maxIPK = d.IPK
		}
		if d.Prestasi > maxPrestasi {
			maxPrestasi = d.Prestasi
		}
		if d.Tanggungan > maxTanggungan {
			maxTanggungan = d.Tanggungan
		}
	}

	if maxIPK == 0 {
		maxIPK = 1
	}
	if maxPrestasi == 0 {
		maxPrestasi = 1
	}
	if maxTanggungan == 0 {
		maxTanggungan = 1
	}

	hasil := make([]HasilRanking, 0, len(data))
	for _, d := range data {
		nPenghasilan := minPenghasilan / d.Penghasilan
		nIPK := d.IPK / maxIPK
		nPrestasi := float64(d.Prestasi) / float64(maxPrestasi)
		nTanggungan := float64(d.Tanggungan) / float64(maxTanggungan)

		skor := (nPenghasilan * bobot["penghasilan"]) +
			(nIPK * bobot["ipk"]) +
			(nPrestasi * bobot["prestasi"]) +
			(nTanggungan * bobot["tanggungan"])

		hasil = append(hasil, HasilRanking{
			Kandidat: d,
			Skor:     skor,
			Status:   tentukanStatus(skor),
		})
	}

	sort.Slice(hasil, func(i, j int) bool {
		return hasil[i].Skor > hasil[j].Skor
	})

	return hasil
}

func tampilkanRanking(data []Kandidat) {
	hasil := hitungRanking(data)
	fmt.Println("\n=== HASIL PERANGKINGAN BEASISWA (SAW - GOLANG) ===")
	if len(hasil) == 0 {
		fmt.Println("Belum ada data kandidat.")
		return
	}

	fmt.Printf("%-5s %-16s %-16s %-6s %-10s %-8s %-7s %s\n",
		"Rank", "Nama", "Penghasilan", "IPK", "Prestasi", "Tangg.", "Skor", "Status")
	fmt.Println(strings.Repeat("-", 88))

	for i, item := range hasil {
		fmt.Printf("#%-4d %-16s %-16s %-6.2f %-10s %-8s %-7.3f %s\n",
			i+1,
			item.Nama,
			formatRupiah(item.Penghasilan),
			item.IPK,
			fmt.Sprintf("%d/5", item.Prestasi),
			fmt.Sprintf("%d org", item.Tanggungan),
			item.Skor,
			item.Status,
		)
	}
}

func bacaInput(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func tambahKandidat(reader *bufio.Reader, data *[]Kandidat) {
	fmt.Println("\n--- Tambah Kandidat Beasiswa ---")
	nama := bacaInput(reader, "Nama lengkap: ")
	if nama == "" {
		fmt.Println("Nama tidak boleh kosong.")
		return
	}

	penghasilanStr := bacaInput(reader, "Penghasilan ortu per bulan (angka saja, misal 2500000): ")
	ipkStr := bacaInput(reader, "IPK (0.00 - 4.00): ")
	fmt.Println("Skor prestasi: 1=Tidak ada, 2=Sekolah/Kampus, 3=Kota/Kab, 4=Provinsi, 5=Nasional/Internasional")
	prestasiStr := bacaInput(reader, "Pilih skor prestasi (1-5): ")
	tanggunganStr := bacaInput(reader, "Jumlah tanggungan ortu: ")

	penghasilan, err1 := strconv.ParseFloat(penghasilanStr, 64)
	ipk, err2 := strconv.ParseFloat(ipkStr, 64)
	prestasi, err3 := strconv.Atoi(prestasiStr)
	tanggungan, err4 := strconv.Atoi(tanggunganStr)

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		fmt.Println("Input angka tidak valid.")
		return
	}

	if penghasilan <= 0 || ipk < 0.0 || ipk > 4.0 || prestasi < 1 || prestasi > 5 || tanggungan < 1 {
		fmt.Println("Nilai di luar rentang yang diperbolehkan.")
		return
	}

	nextID := 1
	for _, d := range *data {
		if d.ID >= nextID {
			nextID = d.ID + 1
		}
	}

	*data = append(*data, Kandidat{
		ID:          nextID,
		Nama:        nama,
		Penghasilan: penghasilan,
		IPK:         ipk,
		Prestasi:    prestasi,
		Tanggungan:  tanggungan,
	})

	if err := simpanData(*data); err != nil {
		fmt.Println("Gagal menyimpan data:", err)
		return
	}
	fmt.Println("Kandidat berhasil ditambahkan!")
}

func hapusKandidat(reader *bufio.Reader, data *[]Kandidat) {
	tampilkanRanking(*data)
	if len(*data) == 0 {
		return
	}

	idStr := bacaInput(reader, "\nMasukkan ID kandidat yang ingin dihapus (0 untuk batal): ")
	targetID, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("ID harus berupa angka.")
		return
	}
	if targetID == 0 {
		return
	}

	baru := make([]Kandidat, 0, len(*data))
	ditemukan := false
	for _, d := range *data {
		if d.ID == targetID {
			ditemukan = true
			continue
		}
		baru = append(baru, d)
	}

	if !ditemukan {
		fmt.Println("ID kandidat tidak ditemukan.")
		return
	}

	*data = baru
	if err := simpanData(*data); err != nil {
		fmt.Println("Gagal menyimpan data:", err)
		return
	}
	fmt.Println("Data kandidat berhasil dihapus.")
}

func main() {
	data, err := muatData()
	if err != nil {
		fmt.Println("Error memuat data:", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n=== MENU SELEKSI BEASISWA (GOLANG) ===")
		fmt.Println("1. Lihat hasil perangkingan")
		fmt.Println("2. Tambah kandidat")
		fmt.Println("3. Hapus kandidat (berdasarkan ID)")
		fmt.Println("4. Keluar")

		pilihan := bacaInput(reader, "Pilih menu (1-4): ")
		switch pilihan {
		case "1":
			tampilkanRanking(data)
		case "2":
			tambahKandidat(reader, &data)
		case "3":
			hapusKandidat(reader, &data)
		case "4":
			fmt.Println("Sampai jumpa!")
			return
		default:
			fmt.Println("Pilihan tidak tersedia.")
		}
	}
}