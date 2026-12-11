output "availability_zone" {
  value = local.az
}

output "ami" {
  value = "${data.aws_ami.ubuntu.name} (${data.aws_ami.ubuntu.id})"
}

output "public_ips" {
  value = { for k, v in aws_instance.this : k => v.public_ip }
}

output "ssh" {
  description = "各VMへの SSH コマンド"
  value       = { for k, v in aws_instance.this : k => "ssh ubuntu@${v.public_ip}" }
}

output "fetch_results" {
  description = "計測結果を手元の results/ に持ってくるコマンド（リポジトリのルートで実行）"
  value       = "rsync -av --exclude '*.json' --exclude '*.log' ubuntu@${aws_instance.this["loadgen"].public_ip}:/opt/swms/results/ results/"
}
