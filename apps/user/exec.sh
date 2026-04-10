
# 根据proto文件生成rpc服务
goctl rpc protoc ./apps/user/rpc/user.proto --go_out=./apps/user/rpc --go-grpc_out=./apps/user/rpc --zrpc_out=./apps/user/rpc

# 生成模型文件
goctl model mysql ddl -src="./deploy/sql/user.sql" -dir="./apps/user/models/" -c

# 根据api文件生成代码
goctl api go -api apps/user/api/user.api -dir apps/user/api -style gozero