package ir_hash

import (
	"encoding/base64"

	pb "github.com/akitasoftware/akita-ir/go/api_spec"
)

func HashWitnessToString(w *pb.Witness) string {
	var buf [8]byte
	return base64.URLEncoding.EncodeToString(HashWitness(w, buf[:]))
}

func HashDataToString(d *pb.Data) string {
	var buf [8]byte
	return base64.URLEncoding.EncodeToString(HashData(d, buf[:]))
}

func HashDataMetaToString(d *pb.DataMeta) string {
	var buf [8]byte
	return base64.URLEncoding.EncodeToString(HashDataMeta(d, buf[:]))
}

// TODO: take any proto.Message or interface{} and hash it?
