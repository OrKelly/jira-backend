#!/bin/bash

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TEMPLATE_DIR="$SCRIPT_DIR"
COMPOSE_DIR="$SCRIPT_DIR/../compose"

if [ -z "$ENV_SUBST" ]; then
  if ! command -v envsubst &> /dev/null; then
    echo "❌ Ошибка: envsubst не найден в системе и не передан через ENV_SUBST!"
    echo "Запустите скрипт через task env:generate"
    exit 1
  fi
  ENV_SUBST=envsubst
fi

if [ ! -f "$SCRIPT_DIR/.env" ]; then
  echo "Ошибка: Файл $SCRIPT_DIR/.env не найден!"
  exit 1
fi

set -a
source "$SCRIPT_DIR/.env"
set +a

process_template() {
  local service=$1
  local template="$TEMPLATE_DIR/${service}.env.template"
  local output="$COMPOSE_DIR/${service}/.env"
  
  echo "Обработка шаблона для сервиса $service..."
  
  if [ ! -f "$template" ]; then
    echo "⚠️ Шаблон $template не найден, пропускаем..."
    return 0
  fi

  mkdir -p "$(dirname "$output")"

  $ENV_SUBST < "$template" > "$output"
  
  echo "✅ Создан файл $output"
}

if [ -z "$SERVICES" ]; then
  echo "⚠️ Переменная SERVICES не задана. Нет сервисов для обработки."
  exit 0
fi

IFS=',' read -ra services <<< "$SERVICES"
echo "🔍 Обрабатываем сервисы: ${services[*]}"

success_count=0
skip_count=0
for service in "${services[@]}"; do
  process_template "$service"
  if [ -f "$TEMPLATE_DIR/${service}.env.template" ]; then
    ((success_count++))
  else
    ((skip_count++))
  fi
done

if [ $success_count -eq 0 ]; then
  echo "⚠️ Ни один .env файл не создан. Проверьте список сервисов и наличие шаблонов."
else
  echo "🎉 Генерация завершена: $success_count файлов создано, $skip_count шаблонов пропущено"
fi 