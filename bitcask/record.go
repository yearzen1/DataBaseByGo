package bitcask

type Record struct {
	header RecordHeader
	value  string
}
// 17byte + x byte

