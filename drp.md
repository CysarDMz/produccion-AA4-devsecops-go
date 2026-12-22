Plan de Recuperación ante Desastres (DRP)

## 1. Alcance
Sistema de despliegue de la app Go (produccion-AA4-devsecops-go):
- Código y pipeline: GitHub (ramas main y develop, GitHub Actions)
- Imágenes: ghcr.io/cysardmz/produccion-aa4-devsecops-go (tags latest, staging y SHA)
- Servidor bastión: runner self-hosted, /opt/app-go/prod (8090), /opt/app-go/staging (8091)
- Monitorización: Uptime Kuma (3001), datos en /opt/monitoring/uptime-kuma

## 2. Activos y prioridad

| 1 | App en producción (contenedor 8090) | Servicio caído | 0 (imagen en GHCR) | 15 min |
| 2 | Repositorio GitHub | Se pierde código y pipeline | Último push | 1 h (clon espejo) |
| 3 | Servidor bastión y runner | No se puede desplegar | 24 h | 2 h |
| 4 | Ficheros docker-compose y configuración (/opt/app-go) | Hay que reconstruirlos | 24 h | 1 h |
| 5 | Uptime Kuma (histórico y alertas) | Sin monitorización | 7 días | 4 h |
| 6 | Staging | Sin preproducción | n/a | 8 h |

## 3. Copias de seguridad
- Código: GitHub más un clon espejo (`git clone --mirror`) en otro lugar.
- Imágenes: versionadas por SHA en GHCR (permiten rollback).
- Configuración: copia de /opt/app-go y /opt/monitoring con tar o restic, diaria, a un destino externo.
- Secretos (token del bot, tokens del runner): en gestor de contraseñas, nunca en el repo.
- Regla 3-2-1: 3 copias, 2 soportes, 1 fuera del servidor.

## 4. Escenarios y procedimientos
### 4.1 Contenedor caído
1. Alerta de Uptime Kuma (Telegram o Discord).
2. `docker ps -a` y `docker logs app-go-prod`.
3. `cd /opt/app-go/prod && docker compose up -d`.
4. Verificar `curl http://localhost:8090/health`.

### 4.2 Despliegue defectuoso (rollback)
1. Identificar el SHA de la última versión buena en GHCR o en el historial de Actions.
2. En el servidor, fijar la imagen a ese SHA en el docker-compose.yml de /opt/app-go/prod.
3. `docker compose pull && docker compose up -d`.
4. Verificar /health y abrir un PR con `git revert` del commit defectuoso.

### 4.3 Pérdida del servidor
1. Aprovisionar un servidor nuevo, instalar Docker y el usuario sin root en el grupo docker.
2. Restaurar /opt/app-go y /opt/monitoring desde la copia.
3. Registrar un nuevo runner (Settings > Actions > Runners) e instalarlo como servicio (`./svc.sh install && ./svc.sh start`).
4. Lanzar el pipeline o hacer `docker compose up -d` en prod y staging.
5. Reconfigurar Uptime Kuma y las notificaciones.

### 4.4 Runner comprometido o caído
1. Parar el servicio y eliminar el runner en GitHub.
2. Revocar tokens y rotar secretos.
3. Reinstalar el runner con un token nuevo.

### 4.5 Cuenta o repo de GitHub comprometidos
1. Cambiar contraseñas, revocar tokens y claves SSH, revisar Settings > Security log.
2. Restaurar desde el clon espejo.
3. Revisar ramas protegidas y workflows.

## 5. Pruebas del DRP

Parada de contenedor y alerta
Rollback a un SHA anterior
Restauración desde copia

## 6. Responsables y comunicación
Rellenar: responsable técnico, suplente y canal de aviso.

## 7. Limitaciones y mejoras
- Logs centralizados con Loki y Grafana (pendiente).
- Repo público con runner propio: valorar repo privado o runners efímeros.
- Copia automática y cifrada con restic.
