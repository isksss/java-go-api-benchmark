# ---- APIサーバーVM: Docker と8実装のイメージ ----
# docs/08: APIサーバーは Docker で1コンテナだけ動かす（--network host）。起動・停止は infra/scripts/bench.sh が行う。
apt-get install -y docker.io
systemctl enable --now docker
usermod -aG docker ubuntu
mkdir -p /var/log/swms && chown ubuntu:ubuntu /var/log/swms

cd /opt/swms
for impl in std-sqlc gin-sqlc echo-sqlc std-gorm gin-gorm echo-gorm; do
  docker build --build-arg CMD_NAME=$impl -t swms-$impl go/
done
for module in jdbc jpa; do
  docker build --build-arg MODULE=$module -t swms-j-$module java/
done
docker images --format '{{.Repository}} {{.Size}}' | grep '^swms-' | tee /var/log/swms/images.txt

touch /var/lib/swms-ready
