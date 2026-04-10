
# 根据proto文件生成rpc服务
goctl rpc protoc ./apps/social/rpc/social.proto --go_out=./apps/social/rpc --go-grpc_out=./apps/social/rpc --zrpc_out=./apps/social/rpc

# 生成模型文件
goctl model mysql ddl -src="./deploy/sql/social.sql" -dir="./apps/social/socialmodels/" -c

# 根据api文件生成代码
goctl api go -api apps/social/api/social.api -dir apps/social/api -style gozero