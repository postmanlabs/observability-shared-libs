package ir_hash

import (
	pb "github.com/akitasoftware/akita-ir/go/api_spec"
	wrapperspb "google.golang.org/protobuf/types/known/wrapperspb"
	"github.com/OneOfOne/xxhash"
)

func HashInt32Value(node *wrapperspb.Int32Value, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Value != 0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Int32(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashInt64Value(node *wrapperspb.Int64Value, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Value != 0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Int64(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashUInt32Value(node *wrapperspb.UInt32Value, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Value != 0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Uint32(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashUInt64Value(node *wrapperspb.UInt64Value, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Value != 0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Uint64(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashFloatValue(node *wrapperspb.FloatValue, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Value != 0.0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Float32(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashDoubleValue(node *wrapperspb.DoubleValue, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Value != 0.0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Float64(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashAkitaAnnotations(node *pb.AkitaAnnotations, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.IsFree != false {
		hash.Write(intHashes[1])
		hash.Write(Hash_Bool(node.IsFree, buf))
	}
	if node.IsSensitive != false {
		hash.Write(intHashes[2])
		hash.Write(Hash_Bool(node.IsSensitive, buf))
	}
	if node.FormatOption != nil {
		hash.Write(intHashes[3])
		hash.Write(HashFormatOption(node.FormatOption, buf))
	}
	return hash.Sum(buf[:0])
}
func HashAPISpec(node *pb.APISpec, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.Methods) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.Methods {
			listHash.Write(HashMethod(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	if len(node.Tags) != 0 {
		hash.Write(intHashes[2])
		pairs := make ([]KeyValuePair, 0, len(node.Tags))
		for k, v := range node.Tags {
			var kv KeyValuePair
			Hash_Unicode(k, kv.KeyHash[:])
			Hash_Unicode(v, kv.ValueHash[:])
			pairs = append(pairs, kv)
		}
		hash.Write(Hash_KeyValues(pairs, buf))
	}
	return hash.Sum(buf[:0])
}
func HashBool(node *pb.Bool, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashBoolType(node.Type, buf))
	}
	if node.Value != false {
		hash.Write(intHashes[2])
		hash.Write(Hash_Bool(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashBoolType(node *pb.BoolType, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Bool(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	return hash.Sum(buf[:0])
}
func HashBytes(node *pb.Bytes, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashBytesType(node.Type, buf))
	}
	if node.Value != nil {
		hash.Write(intHashes[2])
		hash.Write(Hash_Bytes(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashBytesType(node *pb.BytesType, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Bytes(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	return hash.Sum(buf[:0])
}
func HashData(node *pb.Data, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Value.(*pb.Data_Oneof); ok {
		hash.Write(intHashes[6])
		hash.Write(HashOneOf(val.Oneof, buf))
	}
	if val, ok := node.Value.(*pb.Data_Optional); ok {
		hash.Write(intHashes[4])
		hash.Write(HashOptional(val.Optional, buf))
	}
	if val, ok := node.Value.(*pb.Data_Primitive); ok {
		hash.Write(intHashes[1])
		hash.Write(HashPrimitive(val.Primitive, buf))
	}
	if node.Meta != nil {
		hash.Write(intHashes[5])
		hash.Write(HashDataMeta(node.Meta, buf))
	}
	if val, ok := node.Value.(*pb.Data_Struct); ok {
		hash.Write(intHashes[2])
		hash.Write(HashStruct(val.Struct, buf))
	}
	if val, ok := node.Value.(*pb.Data_List); ok {
		hash.Write(intHashes[3])
		hash.Write(HashList(val.List, buf))
	}
	if node.Nullable != false {
		hash.Write(intHashes[7])
		hash.Write(Hash_Bool(node.Nullable, buf))
	}
	return hash.Sum(buf[:0])
}
func HashDataMeta(node *pb.DataMeta, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Meta.(*pb.DataMeta_Grpc); ok {
		hash.Write(intHashes[1])
		hash.Write(HashGRPCMeta(val.Grpc, buf))
	}
	if val, ok := node.Meta.(*pb.DataMeta_Http); ok {
		hash.Write(intHashes[2])
		hash.Write(HashHTTPMeta(val.Http, buf))
	}
	return hash.Sum(buf[:0])
}
func HashDataRef(node *pb.DataRef, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.ValueRef.(*pb.DataRef_PrimitiveRef); ok {
		hash.Write(intHashes[1])
		hash.Write(HashPrimitiveRef(val.PrimitiveRef, buf))
	}
	if val, ok := node.ValueRef.(*pb.DataRef_StructRef); ok {
		hash.Write(intHashes[2])
		hash.Write(HashStructRef(val.StructRef, buf))
	}
	if val, ok := node.ValueRef.(*pb.DataRef_ListRef); ok {
		hash.Write(intHashes[3])
		hash.Write(HashListRef(val.ListRef, buf))
	}
	return hash.Sum(buf[:0])
}
func HashDouble(node *pb.Double, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashDoubleType(node.Type, buf))
	}
	if node.Value != 0.0 {
		hash.Write(intHashes[2])
		hash.Write(Hash_Float64(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashDoubleType(node *pb.DoubleType, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Float64(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	if node.Min != nil {
		hash.Write(intHashes[2])
		hash.Write(HashDoubleValue(node.Min, buf))
	}
	if node.Max != nil {
		hash.Write(intHashes[3])
		hash.Write(HashDoubleValue(node.Max, buf))
	}
	return hash.Sum(buf[:0])
}
func HashExampleValue(node *pb.ExampleValue, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	return hash.Sum(buf[:0])
}
func HashGRPCMeta(node *pb.GRPCMeta, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	return hash.Sum(buf[:0])
}
func HashGRPCMethodMeta(node *pb.GRPCMethodMeta, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	return hash.Sum(buf[:0])
}
func HashHTTPAuth(node *pb.HTTPAuth, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != 0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Int32(int32(node.Type), buf))
	}
	return hash.Sum(buf[:0])
}
func HashHTTPBody(node *pb.HTTPBody, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.ContentType != 0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Int32(int32(node.ContentType), buf))
	}
	if node.OtherType != "" {
		hash.Write(intHashes[2])
		hash.Write(Hash_Unicode(node.OtherType, buf))
	}
	if node.Errors != 0 {
		hash.Write(intHashes[3])
		hash.Write(Hash_Int32(int32(node.Errors), buf))
	}
	return hash.Sum(buf[:0])
}
func HashHTTPCookie(node *pb.HTTPCookie, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Key != "" {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(node.Key, buf))
	}
	return hash.Sum(buf[:0])
}
func HashHTTPEmpty(node *pb.HTTPEmpty, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	return hash.Sum(buf[:0])
}
func HashHTTPHeader(node *pb.HTTPHeader, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Key != "" {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(node.Key, buf))
	}
	return hash.Sum(buf[:0])
}
func HashHTTPMeta(node *pb.HTTPMeta, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Location.(*pb.HTTPMeta_Empty); ok {
		hash.Write(intHashes[6])
		hash.Write(HashHTTPEmpty(val.Empty, buf))
	}
	if val, ok := node.Location.(*pb.HTTPMeta_Cookie); ok {
		hash.Write(intHashes[4])
		hash.Write(HashHTTPCookie(val.Cookie, buf))
	}
	if val, ok := node.Location.(*pb.HTTPMeta_Path); ok {
		hash.Write(intHashes[1])
		hash.Write(HashHTTPPath(val.Path, buf))
	}
	if val, ok := node.Location.(*pb.HTTPMeta_Body); ok {
		hash.Write(intHashes[5])
		hash.Write(HashHTTPBody(val.Body, buf))
	}
	if val, ok := node.Location.(*pb.HTTPMeta_Query); ok {
		hash.Write(intHashes[2])
		hash.Write(HashHTTPQuery(val.Query, buf))
	}
	if val, ok := node.Location.(*pb.HTTPMeta_Header); ok {
		hash.Write(intHashes[3])
		hash.Write(HashHTTPHeader(val.Header, buf))
	}
	if val, ok := node.Location.(*pb.HTTPMeta_Auth); ok {
		hash.Write(intHashes[8])
		hash.Write(HashHTTPAuth(val.Auth, buf))
	}
	if node.ResponseCode != 0 {
		hash.Write(intHashes[7])
		hash.Write(Hash_Int32(node.ResponseCode, buf))
	}
	if val, ok := node.Location.(*pb.HTTPMeta_Multipart); ok {
		hash.Write(intHashes[9])
		hash.Write(HashHTTPMultipart(val.Multipart, buf))
	}
	return hash.Sum(buf[:0])
}
func HashHTTPMethodMeta(node *pb.HTTPMethodMeta, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Obfuscation != 0 {
		hash.Write(intHashes[6])
		hash.Write(Hash_Int32(int32(node.Obfuscation), buf))
	}
	if node.Method != "" {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(node.Method, buf))
	}
	if node.PathTemplate != "" {
		hash.Write(intHashes[2])
		hash.Write(Hash_Unicode(node.PathTemplate, buf))
	}
	if node.Host != "" {
		hash.Write(intHashes[3])
		hash.Write(Hash_Unicode(node.Host, buf))
	}
	return hash.Sum(buf[:0])
}
func HashHTTPMultipart(node *pb.HTTPMultipart, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != "" {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(node.Type, buf))
	}
	return hash.Sum(buf[:0])
}
func HashHTTPPath(node *pb.HTTPPath, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Key != "" {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(node.Key, buf))
	}
	return hash.Sum(buf[:0])
}
func HashHTTPQuery(node *pb.HTTPQuery, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Key != "" {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(node.Key, buf))
	}
	return hash.Sum(buf[:0])
}
func HashInt32(node *pb.Int32, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashInt32Type(node.Type, buf))
	}
	if node.Value != 0 {
		hash.Write(intHashes[2])
		hash.Write(Hash_Int32(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashIndexedDataRef(node *pb.IndexedDataRef, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Index != 0 {
		hash.Write(intHashes[1])
		hash.Write(Hash_Int32(node.Index, buf))
	}
	if node.DataRef != nil {
		hash.Write(intHashes[2])
		hash.Write(HashDataRef(node.DataRef, buf))
	}
	return hash.Sum(buf[:0])
}
func HashInt32Type(node *pb.Int32Type, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Int32(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	if node.Min != nil {
		hash.Write(intHashes[2])
		hash.Write(HashInt32Value(node.Min, buf))
	}
	if node.Max != nil {
		hash.Write(intHashes[3])
		hash.Write(HashInt32Value(node.Max, buf))
	}
	return hash.Sum(buf[:0])
}
func HashInt64(node *pb.Int64, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashInt64Type(node.Type, buf))
	}
	if node.Value != 0 {
		hash.Write(intHashes[2])
		hash.Write(Hash_Int64(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashInt64Type(node *pb.Int64Type, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Int64(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	if node.Min != nil {
		hash.Write(intHashes[2])
		hash.Write(HashInt64Value(node.Min, buf))
	}
	if node.Max != nil {
		hash.Write(intHashes[3])
		hash.Write(HashInt64Value(node.Max, buf))
	}
	return hash.Sum(buf[:0])
}
func HashFloat(node *pb.Float, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashFloatType(node.Type, buf))
	}
	if node.Value != 0.0 {
		hash.Write(intHashes[2])
		hash.Write(Hash_Float32(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashFloatType(node *pb.FloatType, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Float32(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	if node.Min != nil {
		hash.Write(intHashes[2])
		hash.Write(HashFloatValue(node.Min, buf))
	}
	if node.Max != nil {
		hash.Write(intHashes[3])
		hash.Write(HashFloatValue(node.Max, buf))
	}
	return hash.Sum(buf[:0])
}
func HashFormatOption(node *pb.FormatOption, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Format.(*pb.FormatOption_StringFormat); ok {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(val.StringFormat, buf))
	}
	return hash.Sum(buf[:0])
}
func HashList(node *pb.List, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.Elems) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.Elems {
			listHash.Write(HashData(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	return hash.Sum(buf[:0])
}
func HashListRef(node *pb.ListRef, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Ref.(*pb.ListRef_FullList); ok {
		hash.Write(intHashes[1])
		hash.Write(HashListRef_FullListRef(val.FullList, buf))
	}
	if val, ok := node.Ref.(*pb.ListRef_ElemRef); ok {
		hash.Write(intHashes[2])
		hash.Write(HashIndexedDataRef(val.ElemRef, buf))
	}
	return hash.Sum(buf[:0])
}
func HashListRef_FullListRef(node *pb.ListRef_FullListRef, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	return hash.Sum(buf[:0])
}
func HashMapData(node *pb.MapData, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Key != nil {
		hash.Write(intHashes[1])
		hash.Write(HashData(node.Key, buf))
	}
	if node.Value != nil {
		hash.Write(intHashes[2])
		hash.Write(HashData(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashMethod(node *pb.Method, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Meta != nil {
		hash.Write(intHashes[4])
		hash.Write(HashMethodMeta(node.Meta, buf))
	}
	if node.Id != nil {
		hash.Write(intHashes[1])
		hash.Write(HashMethodID(node.Id, buf))
	}
	if len(node.Args) != 0 {
		hash.Write(intHashes[2])
		pairs := make ([]KeyValuePair, 0, len(node.Args))
		for k, v := range node.Args {
			var kv KeyValuePair
			Hash_Unicode(k, kv.KeyHash[:])
			HashData(v, kv.ValueHash[:])
			pairs = append(pairs, kv)
		}
		hash.Write(Hash_KeyValues(pairs, buf))
	}
	if len(node.Responses) != 0 {
		hash.Write(intHashes[3])
		pairs := make ([]KeyValuePair, 0, len(node.Responses))
		for k, v := range node.Responses {
			var kv KeyValuePair
			Hash_Unicode(k, kv.KeyHash[:])
			HashData(v, kv.ValueHash[:])
			pairs = append(pairs, kv)
		}
		hash.Write(Hash_KeyValues(pairs, buf))
	}
	return hash.Sum(buf[:0])
}
func HashMethodID(node *pb.MethodID, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Name != "" {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(node.Name, buf))
	}
	if node.ApiType != 0 {
		hash.Write(intHashes[2])
		hash.Write(Hash_Int32(int32(node.ApiType), buf))
	}
	return hash.Sum(buf[:0])
}
func HashMethodMeta(node *pb.MethodMeta, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Meta.(*pb.MethodMeta_Grpc); ok {
		hash.Write(intHashes[1])
		hash.Write(HashGRPCMethodMeta(val.Grpc, buf))
	}
	if val, ok := node.Meta.(*pb.MethodMeta_Http); ok {
		hash.Write(intHashes[2])
		hash.Write(HashHTTPMethodMeta(val.Http, buf))
	}
	return hash.Sum(buf[:0])
}
func HashNone(node *pb.None, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	return hash.Sum(buf[:0])
}
func HashOneOf(node *pb.OneOf, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.Options) != 0 {
		hash.Write(intHashes[1])
		pairs := make ([]KeyValuePair, 0, len(node.Options))
		for k, v := range node.Options {
			var kv KeyValuePair
			Hash_Unicode(k, kv.KeyHash[:])
			HashData(v, kv.ValueHash[:])
			pairs = append(pairs, kv)
		}
		hash.Write(Hash_KeyValues(pairs, buf))
	}
	if node.PotentialConflict != false {
		hash.Write(intHashes[2])
		hash.Write(Hash_Bool(node.PotentialConflict, buf))
	}
	return hash.Sum(buf[:0])
}
func HashOptional(node *pb.Optional, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Value.(*pb.Optional_Data); ok {
		hash.Write(intHashes[1])
		hash.Write(HashData(val.Data, buf))
	}
	if val, ok := node.Value.(*pb.Optional_None); ok {
		hash.Write(intHashes[2])
		hash.Write(HashNone(val.None, buf))
	}
	return hash.Sum(buf[:0])
}
func HashPrimitive(node *pb.Primitive, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Value.(*pb.Primitive_Int64Value); ok {
		hash.Write(intHashes[6])
		hash.Write(HashInt64(val.Int64Value, buf))
	}
	if val, ok := node.Value.(*pb.Primitive_StringValue); ok {
		hash.Write(intHashes[4])
		hash.Write(HashString(val.StringValue, buf))
	}
	if node.TypeHint != "" {
		hash.Write(intHashes[1])
		hash.Write(Hash_Unicode(node.TypeHint, buf))
	}
	if node.AkitaAnnotations != nil {
		hash.Write(intHashes[11])
		hash.Write(HashAkitaAnnotations(node.AkitaAnnotations, buf))
	}
	if val, ok := node.Value.(*pb.Primitive_Int32Value); ok {
		hash.Write(intHashes[5])
		hash.Write(HashInt32(val.Int32Value, buf))
	}
	if val, ok := node.Value.(*pb.Primitive_BoolValue); ok {
		hash.Write(intHashes[2])
		hash.Write(HashBool(val.BoolValue, buf))
	}
	if len(node.Formats) != 0 {
		hash.Write(intHashes[13])
		pairs := make ([]KeyValuePair, 0, len(node.Formats))
		for k, v := range node.Formats {
			var kv KeyValuePair
			Hash_Unicode(k, kv.KeyHash[:])
			Hash_Bool(v, kv.ValueHash[:])
			pairs = append(pairs, kv)
		}
		hash.Write(Hash_KeyValues(pairs, buf))
	}
	if val, ok := node.Value.(*pb.Primitive_FloatValue); ok {
		hash.Write(intHashes[10])
		hash.Write(HashFloat(val.FloatValue, buf))
	}
	if node.FormatKind != "" {
		hash.Write(intHashes[14])
		hash.Write(Hash_Unicode(node.FormatKind, buf))
	}
	if val, ok := node.Value.(*pb.Primitive_BytesValue); ok {
		hash.Write(intHashes[3])
		hash.Write(HashBytes(val.BytesValue, buf))
	}
	if val, ok := node.Value.(*pb.Primitive_Uint64Value); ok {
		hash.Write(intHashes[8])
		hash.Write(HashUint64(val.Uint64Value, buf))
	}
	if val, ok := node.Value.(*pb.Primitive_Uint32Value); ok {
		hash.Write(intHashes[7])
		hash.Write(HashUint32(val.Uint32Value, buf))
	}
	if val, ok := node.Value.(*pb.Primitive_DoubleValue); ok {
		hash.Write(intHashes[9])
		hash.Write(HashDouble(val.DoubleValue, buf))
	}
	if node.ContainsRandomValue != false {
		hash.Write(intHashes[12])
		hash.Write(Hash_Bool(node.ContainsRandomValue, buf))
	}
	return hash.Sum(buf[:0])
}
func HashPrimitiveRef(node *pb.PrimitiveRef, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if val, ok := node.Type.(*pb.PrimitiveRef_Uint32Type); ok {
		hash.Write(intHashes[6])
		hash.Write(HashUint32Type(val.Uint32Type, buf))
	}
	if val, ok := node.Type.(*pb.PrimitiveRef_Int32Type); ok {
		hash.Write(intHashes[4])
		hash.Write(HashInt32Type(val.Int32Type, buf))
	}
	if val, ok := node.Type.(*pb.PrimitiveRef_BoolType); ok {
		hash.Write(intHashes[1])
		hash.Write(HashBoolType(val.BoolType, buf))
	}
	if val, ok := node.Type.(*pb.PrimitiveRef_Int64Type); ok {
		hash.Write(intHashes[5])
		hash.Write(HashInt64Type(val.Int64Type, buf))
	}
	if val, ok := node.Type.(*pb.PrimitiveRef_BytesType); ok {
		hash.Write(intHashes[2])
		hash.Write(HashBytesType(val.BytesType, buf))
	}
	if val, ok := node.Type.(*pb.PrimitiveRef_StringType); ok {
		hash.Write(intHashes[3])
		hash.Write(HashStringType(val.StringType, buf))
	}
	if val, ok := node.Type.(*pb.PrimitiveRef_DoubleType); ok {
		hash.Write(intHashes[8])
		hash.Write(HashDoubleType(val.DoubleType, buf))
	}
	if val, ok := node.Type.(*pb.PrimitiveRef_Uint64Type); ok {
		hash.Write(intHashes[7])
		hash.Write(HashUint64Type(val.Uint64Type, buf))
	}
	if val, ok := node.Type.(*pb.PrimitiveRef_FloatType); ok {
		hash.Write(intHashes[9])
		hash.Write(HashFloatType(val.FloatType, buf))
	}
	return hash.Sum(buf[:0])
}
func HashStringType(node *pb.StringType, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Unicode(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	if node.Regex != "" {
		hash.Write(intHashes[2])
		hash.Write(Hash_Unicode(node.Regex, buf))
	}
	return hash.Sum(buf[:0])
}
func HashString(node *pb.String, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashStringType(node.Type, buf))
	}
	if node.Value != "" {
		hash.Write(intHashes[2])
		hash.Write(Hash_Unicode(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashStruct(node *pb.Struct, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.Fields) != 0 {
		hash.Write(intHashes[1])
		pairs := make ([]KeyValuePair, 0, len(node.Fields))
		for k, v := range node.Fields {
			var kv KeyValuePair
			Hash_Unicode(k, kv.KeyHash[:])
			HashData(v, kv.ValueHash[:])
			pairs = append(pairs, kv)
		}
		hash.Write(Hash_KeyValues(pairs, buf))
	}
	if node.MapType != nil {
		hash.Write(intHashes[2])
		hash.Write(HashMapData(node.MapType, buf))
	}
	return hash.Sum(buf[:0])
}
func HashStructRef(node *pb.StructRef, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	return hash.Sum(buf[:0])
}
func HashUint32(node *pb.Uint32, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashUint32Type(node.Type, buf))
	}
	if node.Value != 0 {
		hash.Write(intHashes[2])
		hash.Write(Hash_Uint32(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashUint32Type(node *pb.Uint32Type, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Uint32(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	if node.Min != nil {
		hash.Write(intHashes[2])
		hash.Write(HashUInt32Value(node.Min, buf))
	}
	if node.Max != nil {
		hash.Write(intHashes[3])
		hash.Write(HashUInt32Value(node.Max, buf))
	}
	return hash.Sum(buf[:0])
}
func HashUint64(node *pb.Uint64, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Type != nil {
		hash.Write(intHashes[1])
		hash.Write(HashUint64Type(node.Type, buf))
	}
	if node.Value != 0 {
		hash.Write(intHashes[2])
		hash.Write(Hash_Uint64(node.Value, buf))
	}
	return hash.Sum(buf[:0])
}
func HashUint64Type(node *pb.Uint64Type, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if len(node.FixedValues) != 0 {
		hash.Write(intHashes[1])
		listHash := xxhash.New64()
		listHash.Write([]byte("l"))
		for _, v := range node.FixedValues {
			listHash.Write(Hash_Uint64(v, buf))
		}
		hash.Write(listHash.Sum(buf[:0]))
	}
	if node.Min != nil {
		hash.Write(intHashes[2])
		hash.Write(HashUInt64Value(node.Min, buf))
	}
	if node.Max != nil {
		hash.Write(intHashes[3])
		hash.Write(HashUInt64Value(node.Max, buf))
	}
	return hash.Sum(buf[:0])
}
func HashWitness(node *pb.Witness, buf []byte) []byte {
	hash := xxhash.New64()
	hash.Write([]byte("d"))
	if node.Method != nil {
		hash.Write(intHashes[1])
		hash.Write(HashMethod(node.Method, buf))
	}
	return hash.Sum(buf[:0])
}

var ProtobufFileHashes map[string][]byte = map[string][]byte{"method.proto": []byte{251, 52, 51, 144, 109, 177, 9, 0}, "witness.proto": []byte{42, 213, 185, 25, 124, 226, 76, 187}, "types.proto": []byte{98, 84, 34, 180, 249, 140, 214, 227}, "spec.proto": []byte{13, 101, 129, 126, 232, 252, 1, 146}}
