# 根据proto文件生成rpc服务
goctl rpc protoc ./apps/im/rpc/im.proto --go_out=./apps/im/rpc --go-grpc_out=./apps/im/rpc --zrpc_out=./apps/im/rpc

# 生成mongo db的模型文件，和mysql是有区别的，默认生成包名是model，这需要手动改为文件夹名称
goctl model mongo --type chatLog --dir ./apps/im/immodels
goctl model mongo --type conversation --dir ./apps/im/immodels
goctl model mongo --type conversations --dir ./apps/im/immodels


# 根据api文件生成代码
goctl api go -api apps/im/api/im.api -dir apps/im/api -style gozero
