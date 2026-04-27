## protobuf

## HOWTO
```bash
protoc \
  --go_out=. --go_opt=paths=source_relative \
  --go_opt=Mapi/proto/gophkeeper.proto=github.com/MaksimMakarenko1001/ya-go-advanced-gophkeeper/api/proto \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  --go-grpc_opt=Mapi/proto/gophkeeper.proto=github.com/MaksimMakarenko1001/ya-go-advanced-gophkeeper/api/proto \
  --go_opt=default_api_level=API_OPAQUE \
  api/proto/gophkeeper.proto
```