#!/bin/bash

echo "🧪 Testing TinyURL Analytics Service"
echo "===================================="

BASE_URL="http://localhost:3000"
API_KEY="your-secret-api-key-here"

# Colores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Función para mostrar resultados
show_result() {
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✅ $2${NC}"
    else
        echo -e "${RED}❌ $2${NC}"
    fi
}

# Función para hacer pausa entre tests
pause_test() {
    echo -e "${YELLOW}⏳ Esperando $1 segundos para que se procesen los eventos...${NC}"
    sleep $1
}

echo ""
echo "1. Verificando que el servicio esté ejecutándose..."
HEALTH_CHECK=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/health")
if [ "$HEALTH_CHECK" = "200" ]; then
    show_result 0 "Servicio está activo"
else
    show_result 1 "Servicio no responde. Código: $HEALTH_CHECK"
    exit 1
fi

echo ""
echo "2. Creando URLs cortas para generar datos de analytics..."

# Crear primera URL
echo "   Creando URL #1..."
RESPONSE1=$(curl -s -X POST "$BASE_URL/api/v1/shorten" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"url": "https://www.google.com/search?q=golang+analytics"}')

SHORT_CODE1=$(echo "$RESPONSE1" | jq -r '.short_code' 2>/dev/null)

if [ "$SHORT_CODE1" != "null" ] && [ "$SHORT_CODE1" != "" ] && [ "$SHORT_CODE1" != "jq: not found" ]; then
    show_result 0 "URL #1 creada: $SHORT_CODE1"
else
    echo "   Respuesta: $RESPONSE1"
    show_result 1 "Error creando URL #1"
    exit 1
fi

# Crear segunda URL
echo "   Creando URL #2..."
RESPONSE2=$(curl -s -X POST "$BASE_URL/api/v1/shorten" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"url": "https://github.com/gofiber/fiber"}')

SHORT_CODE2=$(echo "$RESPONSE2" | jq -r '.short_code' 2>/dev/null)

if [ "$SHORT_CODE2" != "null" ] && [ "$SHORT_CODE2" != "" ] && [ "$SHORT_CODE2" != "jq: not found" ]; then
    show_result 0 "URL #2 creada: $SHORT_CODE2"
else
    show_result 1 "Error creando URL #2"
fi

echo ""
echo "3. Generando eventos de redirección para analytics..."

# Generar varios clicks con diferentes User-Agents y Referers
USER_AGENTS=(
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/91.0"
    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Safari/14.1"
    "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Firefox/89.0"
    "Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) Safari/604.1"
)

REFERERS=(
    "https://www.google.com/"
    "https://twitter.com/"
    "https://github.com/"
    ""
)

echo "   Generando 10 clicks en $SHORT_CODE1..."
for i in {1..10}; do
    UA_INDEX=$((i % 4))
    REF_INDEX=$((i % 4))
    
    curl -s -o /dev/null \
        -H "User-Agent: ${USER_AGENTS[$UA_INDEX]}" \
        -H "Referer: ${REFERERS[$REF_INDEX]}" \
        "$BASE_URL/$SHORT_CODE1" &
done

echo "   Generando 5 clicks en $SHORT_CODE2..."
for i in {1..5}; do
    UA_INDEX=$((i % 2))
    REF_INDEX=$((i % 2))
    
    curl -s -o /dev/null \
        -H "User-Agent: ${USER_AGENTS[$UA_INDEX]}" \
        -H "Referer: ${REFERERS[$REF_INDEX]}" \
        "$BASE_URL/$SHORT_CODE2" &
done

wait # Esperar a que terminen todos los curls en background

show_result 0 "15 eventos de redirección generados"

# Esperar a que Kafka procese los eventos
pause_test 10

echo ""
echo "4. Probando endpoint de analytics sin autenticación..."
UNAUTH_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/v1/stats/$SHORT_CODE1")
if [ "$UNAUTH_RESPONSE" = "401" ]; then
    show_result 0 "Autenticación requerida correctamente"
else
    show_result 1 "Problema con autenticación. Código: $UNAUTH_RESPONSE"
fi

echo ""
echo "5. Probando endpoint con código inexistente..."
NOTFOUND_RESPONSE=$(curl -s "$BASE_URL/api/v1/stats/NOEXIST" \
    -H "Authorization: Bearer $API_KEY")

echo "   Respuesta para código inexistente:"
echo "   $NOTFOUND_RESPONSE" | jq '.' 2>/dev/null || echo "   $NOTFOUND_RESPONSE"

echo ""
echo "6. Obteniendo estadísticas para $SHORT_CODE1..."
STATS_RESPONSE1=$(curl -s "$BASE_URL/api/v1/stats/$SHORT_CODE1" \
    -H "Authorization: Bearer $API_KEY")

echo "   Respuesta completa:"
echo "$STATS_RESPONSE1" | jq '.' 2>/dev/null || echo "$STATS_RESPONSE1"

# Validar campos específicos
if echo "$STATS_RESPONSE1" | jq -e '.short_code' >/dev/null 2>&1; then
    show_result 0 "Campo 'short_code' presente"
else
    show_result 1 "Campo 'short_code' faltante"
fi

if echo "$STATS_RESPONSE1" | jq -e '.total_clicks' >/dev/null 2>&1; then
    TOTAL_CLICKS=$(echo "$STATS_RESPONSE1" | jq -r '.total_clicks' 2>/dev/null)
    show_result 0 "Campo 'total_clicks' presente: $TOTAL_CLICKS"
else
    show_result 1 "Campo 'total_clicks' faltante"
fi

if echo "$STATS_RESPONSE1" | jq -e '.unique_clicks' >/dev/null 2>&1; then
    UNIQUE_CLICKS=$(echo "$STATS_RESPONSE1" | jq -r '.unique_clicks' 2>/dev/null)
    show_result 0 "Campo 'unique_clicks' presente: $UNIQUE_CLICKS"
else
    show_result 1 "Campo 'unique_clicks' faltante"
fi

if echo "$STATS_RESPONSE1" | jq -e '.clicks_by_day' >/dev/null 2>&1; then
    show_result 0 "Campo 'clicks_by_day' presente"
else
    show_result 1 "Campo 'clicks_by_day' faltante"
fi

if echo "$STATS_RESPONSE1" | jq -e '.top_referers' >/dev/null 2>&1; then
    show_result 0 "Campo 'top_referers' presente"
else
    show_result 1 "Campo 'top_referers' faltante"
fi

if echo "$STATS_RESPONSE1" | jq -e '.top_user_agents' >/dev/null 2>&1; then
    show_result 0 "Campo 'top_user_agents' presente"
else
    show_result 1 "Campo 'top_user_agents' faltante"
fi

echo ""
echo "7. Probando con parámetros de fecha..."
FROM_DATE="2024-01-01T00:00:00Z"
TO_DATE=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

STATS_WITH_DATES=$(curl -s "$BASE_URL/api/v1/stats/$SHORT_CODE1?from=$FROM_DATE&to=$TO_DATE" \
    -H "Authorization: Bearer $API_KEY")

echo "   Respuesta con fechas específicas:"
echo "$STATS_WITH_DATES" | jq '.' 2>/dev/null || echo "$STATS_WITH_DATES"

echo ""
echo "8. Verificando consistencia de datos..."

# Verificar que el total_clicks sea mayor que 0
if [ ! -z "$TOTAL_CLICKS" ] && [ "$TOTAL_CLICKS" -gt 0 ]; then
    show_result 0 "Total clicks > 0: $TOTAL_CLICKS"
else
    show_result 1 "Total clicks no es válido: $TOTAL_CLICKS"
fi

# Verificar que unique_clicks sea <= total_clicks
if [ ! -z "$UNIQUE_CLICKS" ] && [ ! -z "$TOTAL_CLICKS" ] && [ "$UNIQUE_CLICKS" -le "$TOTAL_CLICKS" ]; then
    show_result 0 "Unique clicks <= Total clicks ($UNIQUE_CLICKS <= $TOTAL_CLICKS)"
else
    show_result 1 "Inconsistencia en clicks: unique=$UNIQUE_CLICKS, total=$TOTAL_CLICKS"
fi

echo ""
echo "9. Limpieza: eliminando URLs de prueba..."
curl -s -X DELETE "$BASE_URL/api/v1/delete/$SHORT_CODE1" \
    -H "Authorization: Bearer $API_KEY" >/dev/null
curl -s -X DELETE "$BASE_URL/api/v1/delete/$SHORT_CODE2" \
    -H "Authorization: Bearer $API_KEY" >/dev/null

show_result 0 "URLs de prueba eliminadas"

echo ""
echo "=========================================="
echo -e "${GREEN}✅ Pruebas de Analytics completadas!${NC}"
echo ""
echo "NOTAS:"
echo "- Si ves 0 clicks, puede que Kafka/InfluxDB necesiten más tiempo"
echo "- Los eventos se procesan de forma asíncrona"
echo "- Revisa los logs con: docker compose logs -f app"
echo "- Revisa InfluxDB con: docker compose logs -f influxdb"
