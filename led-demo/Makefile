# ==========================================
# TinyGo ESP32-C3 项目 Makefile
# ==========================================

MAIN_FILE := main.go
TARGET := esp32c3-generic

# ==========================================
# 命令部分
# ==========================================

# 默认命令：编译烧录 + 自动重连监视器
.PHONY: all
all: flash monitor

# 编译并烧录到设备
.PHONY: flash
flash:
	@echo "🚀 正在编译并烧录到 $(TARGET) ..."
	tinygo flash -target=$(TARGET) $(MAIN_FILE)
	@echo "✅ 编译并烧录成功！"

# 监视串口输出 (断开自动重连，按 Ctrl+C 退出)
.PHONY: monitor
monitor:
	@echo "👀 连接串口监视器 (自动重连已开启，按 Ctrl+C 退出)..."
	@while true; do \
		tinygo monitor; \
		echo "⚠️  串口断开或设备重启，1秒后自动重连... (按 Ctrl+C 终止)"; \
		sleep 1; \
	done

# 仅编译项目 (快速检查语法错误)
.PHONY: build
build:
	@echo "🔧 仅编译项目..."
	tinygo build -target=$(TARGET) -o firmware.bin $(MAIN_FILE)
	@echo "✅ 编译成功！"

# 清理编译产物
.PHONY: clean
clean:
	@echo "🧹 清理编译文件 ..."
	rm -f firmware.bin
	@echo "✅ 清理完成！"
