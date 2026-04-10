# 此文件用于快速编译保存服务，以及快速拉取服务镜像启动服务

# -------- 保存所有服务到镜像中 ------------
user-rpc-dev:
	@make -f deploy/mk/user-rpc.mk release-test

user-api-dev:
	@make -f deploy/mk/user-api.mk release-test

social-rpc-dev:
	@make -f deploy/mk/social-rpc.mk release-test

social-api-dev:
	@make -f deploy/mk/social-api.mk release-test

im-rpc-dev:
	@make -f deploy/mk/im-rpc.mk release-test

im-api-dev:
	@make -f deploy/mk/im-api.mk release-test

im-ws-dev:
	@make -f deploy/mk/im-ws.mk release-test

task-mq-dev:
	@make -f deploy/mk/task-mq.mk release-test

release-test: user-rpc-dev user-api-dev social-rpc-dev social-api-dev im-rpc-dev im-api-dev im-ws-dev task-mq-dev



# -------- 拉取所有镜像并启动 ------------
install-server:
	cd ./deploy/script && chmod +x release-test.sh && ./release-test.sh