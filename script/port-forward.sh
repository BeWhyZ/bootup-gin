#!/bin/bash

# 定义 kubectl 别名
KDB="kubectl --context c0-dev-k8s -n backend"

# 定义端口映射关系 - 格式: "部署名称:本地端口:容器端口"
SERVICES=(
  "user-service:50063:8080"
  "subscription-rpc:50031:8080"
  "auth-service:50060:8080"
  "shield-censor:50061:8080"
)

# 检查并杀死已存在的端口转发进程
cleanup() {
  echo "清理现有端口转发进程..."
  for service in "${SERVICES[@]}"; do
    IFS=':' read -r name local_port container_port <<< "$service"
    pids=$(lsof -ti:$local_port)
    if [ -n "$pids" ]; then
      echo "杀死端口 $local_port 上的进程: $pids"
      kill $pids 2>/dev/null || true
    fi
  done
}

# 获取Running状态的pod名称
get_running_pod() {
  local name=$1
  echo "查找 $name 的Running状态pod..." >&2
  
  # 获取所有pod及其状态
  local pods_info=$($KDB get pods -l name=$name --sort-by=.metadata.creationTimestamp -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.status.phase}{"\t"}{.status.containerStatuses[0].ready}{"\n"}{end}' 2>/dev/null)
  
  if [ -z "$pods_info" ]; then
    echo "警告: 无法获取 $name 的pod信息" >&2
    return 1
  fi
  
  echo "找到的pods:" >&2
  echo "$pods_info" >&2
  
  # 选择第一个Running且Ready的pod
  local running_pod=$(echo "$pods_info" | grep -E "Running\s+true" | head -1 | cut -f1)
  
  if [ -n "$running_pod" ]; then
    echo "选择pod: $running_pod" >&2
    echo "$running_pod"
    return 0
  else
    echo "警告: 没有找到 $name 的Running且Ready状态的pod" >&2
    # 如果没有Running且Ready的pod，尝试选择任何Running的pod
    local any_running_pod=$(echo "$pods_info" | grep "Running" | head -1 | cut -f1)
    if [ -n "$any_running_pod" ]; then
      echo "选择Running状态的pod: $any_running_pod" >&2
      echo "$any_running_pod"
      return 0
    fi
  fi
  
  return 1
}

# 启动端口转发
start_port_forwarding() {
  echo "开始启动端口转发..."
  
  for service in "${SERVICES[@]}"; do
    IFS=':' read -r name local_port container_port <<< "$service"
    echo "处理服务: $name"

    # 获取Running状态的pod名称
    pod=$(get_running_pod "$name")

    if [ -z "$pod" ]; then
      echo "错误: 找不到 $name 的Running状态pod，跳过此服务"
      continue
    fi

    # 检查端口是否已被占用
    if lsof -i :$local_port >/dev/null 2>&1; then
      echo "警告: 端口 $local_port 已被占用，尝试杀死占用进程"
      pids=$(lsof -ti:$local_port)
      if [ -n "$pids" ]; then
        kill $pids 2>/dev/null || true
        sleep 1
      fi
    fi

    echo "转发 $pod 的 $container_port 端口到本地 $local_port 端口..."
    
    # 启动端口转发
    $KDB port-forward $pod $local_port:$container_port > /tmp/port-forward-$name.log 2>&1 &
    local pid=$!
    
    # 等待一下确保进程启动
    sleep 1
    
    # 检查进程是否成功启动
    if ps -p $pid > /dev/null; then
      echo "$name 端口转发已启动，进程 ID: $pid"
      echo $pid > /tmp/port-forward-$name.pid
    else
      echo "错误: $name 端口转发启动失败"
      # 检查日志文件
      if [ -f "/tmp/port-forward-$name.log" ]; then
        echo "错误日志:"
        tail -5 /tmp/port-forward-$name.log
      fi
    fi
  done
  
  echo "端口转发启动完成"
}

# 显示状态信息
show_status() {
  echo "端口转发状态:"
  for service in "${SERVICES[@]}"; do
    IFS=':' read -r name local_port container_port <<< "$service"
    if [ -f "/tmp/port-forward-$name.pid" ]; then
      pid=$(cat /tmp/port-forward-$name.pid)
      if ps -p $pid > /dev/null; then
        echo "$name: 运行中 (PID: $pid, 本地端口: $local_port)"
      else
        echo "$name: 已停止 (上次 PID: $pid)"
      fi
    else
      echo "$name: 未运行"
    fi
  done
}

# 停止所有端口转发
stop_forwarding() {
  echo "停止所有端口转发..."
  for service in "${SERVICES[@]}"; do
    IFS=':' read -r name local_port container_port <<< "$service"
    if [ -f "/tmp/port-forward-$name.pid" ]; then
      pid=$(cat /tmp/port-forward-$name.pid)
      if ps -p $pid > /dev/null; then
        echo "停止 $name 端口转发 (PID: $pid)"
        kill $pid
      fi
      rm /tmp/port-forward-$name.pid
    fi
  done
}

# 显示调试信息
show_debug() {
  echo "调试信息:"
  for service in "${SERVICES[@]}"; do
    IFS=':' read -r name local_port container_port <<< "$service"
    echo "=== $name ==="
    echo "Pod状态:"
    $KDB get pods -l name=$name -o wide
    echo ""
    echo "Pod详细信息:"
    $KDB get pods -l name=$name -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.status.phase}{"\t"}{.status.containerStatuses[0].ready}{"\n"}{end}'
    echo ""
  done
}

# 处理命令行参数
case "$1" in
  start)
    cleanup
    start_port_forwarding
    ;;
  stop)
    stop_forwarding
    ;;
  restart)
    stop_forwarding
    sleep 2
    start_port_forwarding
    ;;
  status)
    show_status
    ;;
  debug)
    show_debug
    ;;
  *)
    echo "用法: $0 {start|stop|restart|status|debug}"
    echo "  start   - 启动所有端口转发"
    echo "  stop    - 停止所有端口转发"
    echo "  restart - 重启所有端口转发"
    echo "  status  - 显示端口转发状态"
    echo "  debug   - 显示pod调试信息"
    exit 1
    ;;
esac

exit 0
