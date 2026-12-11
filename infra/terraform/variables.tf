variable "name" {
  description = "リソース名の接頭辞とタグ"
  type        = string
  default     = "swms-bench"
}

variable "region" {
  description = "リージョン"
  type        = string
  default     = "ap-northeast-1"
}

variable "allowed_ssh_cidrs" {
  description = "SSH を許可する CIDR（自分のグローバル IP/32 など）"
  type        = list(string)
}

variable "ssh_public_key_path" {
  description = "VM に登録する自分の SSH 公開鍵"
  type        = string
  default     = "~/.ssh/id_ed25519.pub"
}

# docs/08「環境」のインスタンス。S8（スケール）では api_instance_type を c7i.large / c7i.2xlarge に変える。
variable "loadgen_instance_type" {
  description = "負荷生成VM"
  type        = string
  default     = "c7i.4xlarge"
}

variable "api_instance_type" {
  description = "APIサーバーVM"
  type        = string
  default     = "c7i.xlarge"
}

variable "db_instance_type" {
  description = "DB VM"
  type        = string
  default     = "r7i.4xlarge"
}

variable "db_volume_size" {
  description = "DB VM のディスク（GiB）。large データは約14GB、テンプレートとコピーで倍以上使う"
  type        = number
  default     = 200
}

variable "repo_url" {
  description = "各VMに clone するリポジトリ"
  type        = string
  default     = "https://github.com/isksss/java-go-api-benchmark.git"
}

variable "repo_ref" {
  description = "clone するブランチ・タグ・コミット"
  type        = string
  default     = "main"
}
