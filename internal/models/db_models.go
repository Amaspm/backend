package models

import "time"

// Database models matching existing schema
type DaftarUser struct {
	IDUser           int       `json:"id_user" db:"id_user"`
	IDStatus         *int      `json:"id_status" db:"id_status"`
	IDKontakDarurat  *int      `json:"id_kontakdarurat" db:"id_kontakdarurat"`
	Nama             string    `json:"nama" db:"nama"`
	Email            string    `json:"email" db:"email"`
	NoHP             string    `json:"no_hp" db:"no_hp"`
	Alamat           string    `json:"alamat" db:"alamat"`
	Password         string    `json:"-" db:"password"`
	WktDaftar        time.Time `json:"wkt_daftar" db:"wkt_daftar"`
	DibuatPada       time.Time `json:"dibuat_pada" db:"dibuat_pada"`
	DibuatOleh       *int      `json:"dibuat_oleh" db:"dibuat_oleh"`
	DiubahPada       time.Time `json:"diubah_pada" db:"diubah_pada"`
	DiubahOleh       *int      `json:"diubah_oleh" db:"diubah_oleh"`
}

type StatusDriver struct {
	IDStatus     int       `json:"id_status" db:"id_status"`
	StatusDriver string    `json:"status_driver" db:"status_driver"`
	DibuatPada   time.Time `json:"dibuat_pada" db:"dibuat_pada"`
	DibuatOleh   *int      `json:"dibuat_oleh" db:"dibuat_oleh"`
	DiubahPada   time.Time `json:"diubah_pada" db:"diubah_pada"`
	DiubahOleh   *int      `json:"diubah_oleh" db:"diubah_oleh"`
}

type DeliveryOrder struct {
	IDDeliveryOrder   int       `json:"id_delivery_order" db:"id_delivery_order"`
	IDUser            int       `json:"id_user" db:"id_user"`
	IDArmada          int       `json:"id_armada" db:"id_armada"`
	NoDeliveryOrder   string    `json:"no_delivery_order" db:"no_delivery_order"`
	GPSLog            string    `json:"gps_log" db:"gps_log"`
	TanggalKirim      time.Time `json:"tanggal_kirim" db:"tanggal_kirim"`
	TanggalTerima     *time.Time `json:"tanggal_terima" db:"tanggal_terima"`
	StatusDeliver     string    `json:"status_deliver" db:"status_deliver"`
}

type SalesOrder struct {
	IDSalesOrder       int    `json:"id_sales_order" db:"id_sales_order"`
	HargaTotal         float64 `json:"harga_total" db:"harga_total"`
	AlamatJemput       string `json:"alamat_jemput" db:"alamat_jemput"`
	AlamatPengiriman   string `json:"alamat_pengiriman" db:"alamat_pengiriman"`
}

type ArmadaTMS struct {
	IDArmada         int    `json:"id_armada" db:"id_armada"`
	IDTenant         int    `json:"id_tenant" db:"id_tenant"`
	NoMesin          string `json:"no_mesin" db:"no_mesin"`
	NoRangka         string `json:"no_rangka" db:"no_rangka"`
	NoPolisi         string `json:"no_polisi" db:"no_polisi"`
	NoLambung        string `json:"no_lambung" db:"no_lambung"`
	KapasitasMuatan  float64 `json:"kapasitas_muatan" db:"kapasitas_muatan"`
	IDSatuan         int    `json:"id_satuan" db:"id_satuan"`
	IDJenisArmada    int    `json:"id_jenis_armada" db:"id_jenis_armada"`
	IDStatusArmada   int    `json:"id_status_armada" db:"id_status_armada"`
	MerkArmada       string `json:"merk_armada" db:"merk_armada"`
	TahunPembuatan   int    `json:"tahun_pembuatan" db:"tahun_pembuatan"`
	WarnaArmada      string `json:"warna_armada" db:"warna_armada"`
}

type Rating struct {
	IDRating          int       `json:"id_rating" db:"id_rating"`
	IDDeliveryOrder   int       `json:"id_delivery_order" db:"id_delivery_order"`
	Rating            int       `json:"rating" db:"rating"`
	Ulasan            string    `json:"ulasan" db:"ulasan"`
	WaktuRating       time.Time `json:"waktu_rating" db:"waktu_rating"`
	DibuatPada        time.Time `json:"dibuat_pada" db:"dibuat_pada"`
	DibuatOleh        *int      `json:"dibuat_oleh" db:"dibuat_oleh"`
	DiubahPada        time.Time `json:"diubah_pada" db:"diubah_pada"`
	DiubahOleh        *int      `json:"diubah_oleh" db:"diubah_oleh"`
}

type RekeningDriver struct {
	IDRekening   int       `json:"id_rekening" db:"id_rekening"`
	IDUser       int       `json:"id_user" db:"id_user"`
	IDBank       int       `json:"id_bank" db:"id_bank"`
	NomorRekening string   `json:"nomor_rekening" db:"nomor_rekening"`
	StatusAktif   bool     `json:"status_aktif" db:"status_aktif"`
	DibuatPada    time.Time `json:"dibuat_pada" db:"dibuat_pada"`
	DibuatOleh    *int     `json:"dibuat_oleh" db:"dibuat_oleh"`
	DiubahPada    time.Time `json:"diubah_pada" db:"diubah_pada"`
	DiubahOleh    *int     `json:"diubah_oleh" db:"diubah_oleh"`
}

type Bank struct {
	IDBank     int       `json:"id_bank" db:"id_bank"`
	NamaBank   string    `json:"nama_bank" db:"nama_bank"`
	DibuatPada time.Time `json:"dibuat_pada" db:"dibuat_pada"`
	DibuatOleh *int      `json:"dibuat_oleh" db:"dibuat_oleh"`
	DiubahPada time.Time `json:"diubah_pada" db:"diubah_pada"`
	DiubahOleh *int      `json:"diubah_oleh" db:"diubah_oleh"`
}

// Attachment models for file management
type Attachment struct {
	IDAttachment   int       `json:"id_attachment" db:"id_attachment"`
	NamaFile       string    `json:"nama_file" db:"nama_file"`
	PathFile       string    `json:"path_file" db:"path_file"`
	IDJenisFile    int       `json:"id_jenis_file" db:"id_jenis_file"`
	TglUpload      time.Time `json:"tgl_upload" db:"tgl_upload"`
	DeleteFlag     bool      `json:"delete_flag" db:"delete_flag"`
	NoDokumen      *int      `json:"no_dokumen" db:"no_dokumen"`
	MulaiBerlaku   *time.Time `json:"mulai_berlaku" db:"mulai_berlaku"`
	AkhirBerlaku   *time.Time `json:"akhir_berlaku" db:"akhir_berlaku"`
	DibuatOleh     int       `json:"dibuat_oleh" db:"dibuat_oleh"`
	DibuatPada     time.Time `json:"dibuat_pada" db:"dibuat_pada"`
	DiubahOleh     *int      `json:"diubah_oleh" db:"diubah_oleh"`
	DiubahPada     *time.Time `json:"diubah_pada" db:"diubah_pada"`
}

type AttachmentDriver struct {
	IDAttachment int `json:"id_attachment" db:"id_attachment"`
	IDUser       int `json:"id_user" db:"id_user"`
}

type JenisFile struct {
	IDJenisFile        int       `json:"id_jenis_file" db:"id_jenis_file"`
	JenisFile          string    `json:"jenis_file" db:"jenis_file"`
	IDJenisTransaksi   *int      `json:"id_jenis_transaksi" db:"id_jenis_transaksi"`
	MaxUkuran          *int      `json:"max_ukuran" db:"max_ukuran"`
	DibuatOleh         *int      `json:"dibuat_oleh" db:"dibuat_oleh"`
	DibuatPada         *time.Time `json:"dibuat_pada" db:"dibuat_pada"`
	DiubahOleh         *int      `json:"diubah_oleh" db:"diubah_oleh"`
	DiubahPada         *time.Time `json:"diubah_pada" db:"diubah_pada"`
}