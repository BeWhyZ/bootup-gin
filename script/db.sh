#!/bin/bash

# 配置变量
DB_USER="root"
DB_PASS="root"
DB_NAME="bootup"
SQL_FILE="data/db_dump.sql" # 存放所有 INSERT 语句的 SQL 文件路径
DOCKER_CONTAINER="mysql"
DOCKER_COMPOSE_FILE="./docker-compose.yaml"

# 函数：清理数据库（删除并重新创建）
clean_database() {
  echo "正在删除并重新创建数据库 $DB_NAME..."
  docker exec -i "$DOCKER_CONTAINER" bash -c "
mysql -u $DB_USER -p$DB_PASS --default-character-set=utf8mb4 -e '
DROP DATABASE IF EXISTS $DB_NAME;
CREATE DATABASE $DB_NAME CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
'
"
  if [ $? -eq 0 ]; then
    echo "✅ 数据库 $DB_NAME 删除并重新创建成功"
  else
    echo "❌ 数据库 $DB_NAME 删除并重新创建失败"
    exit 1
  fi
}

# 函数：检查服务是否运行
check_services_status() {
  local mysql_running=false
  local redis_running=false
  
  # 检查 MySQL 容器是否运行
  if docker ps --format "table {{.Names}}" | grep -q "^mysql$"; then
    mysql_running=true
    echo "✅ MySQL 服务已经在运行"
  fi
  
  # 检查 Redis 容器是否运行
  if docker ps --format "table {{.Names}}" | grep -q "^redis$"; then
    redis_running=true
    echo "✅ Redis 服务已经在运行"
  fi
  
  # 返回服务状态：0=都在运行，1=部分运行，2=都没运行
  if [ "$mysql_running" = true ] && [ "$redis_running" = true ]; then
    return 0
  elif [ "$mysql_running" = true ] || [ "$redis_running" = true ]; then
    return 1
  else
    return 2
  fi
}

# 函数：启动 Redis 和 MySQL（使用 docker-compose）
start_services() {
  echo "正在检查服务状态..."
  check_services_status
  local status=$?
  
  case $status in
    0)
      echo "✅ Redis 和 MySQL 服务都已经在运行，跳过启动"
      return 0
      ;;
    1)
      echo "⚠️  部分服务已运行，将重新启动所有服务"
      # 先停止所有服务，然后重新启动
      docker-compose -f "$DOCKER_COMPOSE_FILE" down
      sleep 2
      ;;
    2)
      echo "正在启动 Redis 和 MySQL 服务..."
      ;;
  esac
  
  docker-compose -f "$DOCKER_COMPOSE_FILE" up -d
  if [ $? -eq 0 ]; then
    echo "✅ Redis 和 MySQL 服务启动成功"
    # 等待服务完全启动
    sleep 5
  else
    echo "❌ Redis 和 MySQL 服务启动失败"
    exit 1
  fi
}

# 函数：关闭 Redis 和 MySQL（使用 docker-compose）
shutdown_services() {
  echo "正在关闭 Redis 和 MySQL 服务..."
  docker-compose -f "$DOCKER_COMPOSE_FILE" down
  if [ $? -eq 0 ]; then
    echo "✅ Redis 和 MySQL 服务关闭成功"
  else
    echo "❌ Redis 和 MySQL 服务关闭失败"
    exit 1
  fi
}

# 函数：执行数据库迁移
run_migration() {
  echo "正在确保数据库 $DB_NAME 存在..."
  docker exec "$DOCKER_CONTAINER" mysql -u "$DB_USER" -p"$DB_PASS" --default-character-set=utf8mb4 -e "CREATE DATABASE IF NOT EXISTS $DB_NAME CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
  if [ $? -ne 0 ]; then
    echo "❌ 数据库创建失败"
    exit 1
  fi

  echo "正在执行迁移操作..."
  # 检查 goose 是否可用
  if ! command -v goose &> /dev/null; then
    echo "❌ goose 命令未找到，请确保已安装 goose"
    echo "安装方式: go install github.com/pressly/goose/v3/cmd/goose@latest"
    exit 1
  fi
  
  goose -dir ./internal/migrations mysql "$DB_USER:$DB_PASS@tcp(localhost:3306)/$DB_NAME?charset=utf8mb4&parseTime=True&loc=Local" up
  if [ $? -eq 0 ]; then
    echo "✅ 数据库迁移成功"
  else
    echo "❌ 数据库迁移失败"
    exit 1
  fi

  echo "正在运行 gentool..."
  if ! command -v gentool &> /dev/null; then
    echo "❌ gentool 命令未找到，跳过 gentool 执行"
    echo "如需安装 gentool，请参考相关文档"
  else
    gentool -c .gentool.tool
    if [ $? -eq 0 ]; then
      echo "✅ gentool 执行成功"
    else
      echo "❌ gentool 执行失败"
      exit 1
    fi
  fi
}

# 函数：检查 SQL 文件是否存在
check_sql_file() {
  if [ ! -f "$SQL_FILE" ]; then
    echo "错误: $SQL_FILE 文件不存在"
    exit 1
  fi
}

# 函数：导入数据到数据库
import_data() {
  check_sql_file

  # 将 SQL 文件复制到 Docker 容器内
  echo "正在将 SQL 文件复制到 Docker 容器..."
  docker cp "$SQL_FILE" "$DOCKER_CONTAINER":/tmp/
  if [ $? -ne 0 ]; then
    echo "❌ SQL 文件复制失败"
    exit 1
  fi

  # 获取 SQL 文件在容器内的路径
  local container_sql_path="/tmp/$(basename "$SQL_FILE")"

  # 在容器内执行 MySQL 命令导入 SQL 文件，设置正确的字符集
  echo "正在导入 SQL 文件的数据到数据库 $DB_NAME..."
  docker exec -i "$DOCKER_CONTAINER" bash -c "
    # 设置字符集并导入数据
    mysql -u $DB_USER -p$DB_PASS --default-character-set=utf8mb4 $DB_NAME -e 'SET NAMES utf8mb4; SET CHARACTER SET utf8mb4; SET character_set_connection=utf8mb4;'
    mysql -u $DB_USER -p$DB_PASS --default-character-set=utf8mb4 $DB_NAME < $container_sql_path
  "
  if [ $? -eq 0 ]; then
    echo "✅ 数据导入成功"
  else
    echo "❌ 数据导入失败"
    exit 1
  fi

  # 清理容器内的临时文件
  echo "清理容器内的临时文件..."
  docker exec "$DOCKER_CONTAINER" rm -f "$container_sql_path"
  if [ $? -eq 0 ]; then
    echo "✅ 容器内临时文件清理成功"
  else
    echo "❌ 容器内临时文件清理失败"
    exit 1
  fi
}

# 函数：显示帮助信息
show_help() {
  echo "使用方法: $0 [功能]"
  echo "功能选项:"
  echo "  clean       清理数据库（删除并重新创建）"
  echo "  import      导入数据到数据库"
  echo "  migration   清理数据库并执行迁移操作"
  echo "  start       启动 Redis 和 MySQL 服务"
  echo "  shutdown    关闭 Redis 和 MySQL 服务"
  echo "示例:"
  echo "  $0 clean       # 清理数据库"
  echo "  $0 import      # 导入数据"
  echo "  $0 migration   # 清理数据库并执行迁移"
  echo "  $0 start       # 启动 Redis 和 MySQL 服务"
  echo "  $0 shutdown    # 关闭 Redis 和 MySQL 服务"
}

# 函数：清理数据库并执行迁移
migration() {
  echo "开始清理数据库并执行迁移..."
  
  # 确保服务正在运行
  start_services
  
  # 等待 MySQL 服务完全就绪
  echo "等待 MySQL 服务就绪..."
  local max_attempts=30
  local attempt=1
  
  while [ $attempt -le $max_attempts ]; do
    if docker exec "$DOCKER_CONTAINER" mysql -u "$DB_USER" -p"$DB_PASS" -e "SELECT 1;" > /dev/null 2>&1; then
      echo "✅ MySQL 服务已就绪"
      break
    fi
    
    if [ $attempt -eq $max_attempts ]; then
      echo "❌ MySQL 服务在 $max_attempts 次尝试后仍未就绪"
      exit 1
    fi
    
    echo "等待 MySQL 服务就绪... ($attempt/$max_attempts)"
    sleep 2
    attempt=$((attempt + 1))
  done
  
  clean_database
  run_migration
  echo "✅ 数据库清理和迁移完成"
}

# 主函数：根据参数执行不同功能
main() {
  case "$1" in
    clean)
      clean_database
      ;;
    import)
      import_data
      ;;
    migration)
      start_services
      migration
      ;;
    start)
      start_services
      ;;
    shutdown)
      shutdown_services
      ;;
    *)
      show_help
      ;;
  esac
}

# 检查是否提供了参数
if [ $# -eq 0 ]; then
  show_help
  exit 1
fi

# 执行主函数
main "$1"
