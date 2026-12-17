
#!/bin/bash
set -e

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

python -m grpc_tools.protoc \
  -I. \
  --python_out=python/iraaccess \
  --grpc_python_out=python/iraaccess \
  proto/authzv1/authz.proto

sed -i '' \
  's/from proto.authzv1 import authz_pb2 as proto_dot_authzv1_dot_authz__pb2/from . import authz_pb2 as proto_dot_authzv1_dot_authz__pb2/' \
  python/iraaccess/proto/authzv1/authz_pb2_grpc.py

echo "Python protobuf files generated successfully."
