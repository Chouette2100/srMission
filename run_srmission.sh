#!/bin/sh
set -eu

usage() {
	cat <<'EOF'
Usage:
  ./run_srmission.sh [mission] [noOfRooms] [viewingTime] [comment]

Options:
	-h, --help   Show this help and exit

Defaults (from .vscode/launch.json):
  mission    = Daily (Daily|SW2026-Sep|SW2026-NewComer|listenerupproject|viewreward)
  noOfRooms  = 50
  viewingTime= 35
  comment    = 39

Environment defaults:
  SOPS_AGE_KEY_FILE=/home/chouette/.config/age/key2.txt
  SR_TRACEBACK=1
  SR_HEADLESS=0
	SR_USE_XVFB=1
  SR_BROWSER_BIN=/etc/profiles/per-user/chouette/bin/google-chrome-stable
  SR_WEBGL_MODE=on
	SR_CLEAN_JAR=0
	SR_ADREWARD_NO_PROGRESS_WAIT_SEC=50
EOF
}

is_positive_int() {
	case "$1" in
		""|*[!0-9]*)
			return 1
			;;
		*)
			[ "$1" -ge 1 ]
			;;
	esac
}

case "${1:-}" in
	-h|--help)
		usage
		exit 0
		;;
esac

if [ "$#" -gt 4 ]; then
	echo "Error: too many arguments." >&2
	usage >&2
	exit 1
fi

mission="${1:-Daily}"
no_of_rooms="${2:-50}"
viewing_time="${3:-35}"
comment="${4:-39}"

if [ -z "$mission" ]; then
	echo "Error: mission must not be empty." >&2
	exit 1
fi

if ! is_positive_int "$no_of_rooms"; then
	echo "Error: noOfRooms must be a positive integer: $no_of_rooms" >&2
	exit 1
fi

if ! is_positive_int "$viewing_time"; then
	echo "Error: viewingTime must be a positive integer: $viewing_time" >&2
	exit 1
fi

: "${SOPS_AGE_KEY_FILE:=/home/chouette/.config/age/key2.txt}"
: "${SR_HEADLESS:=0}"
: "${SR_USE_XVFB:=0}"
: "${SR_BROWSER_BIN:=/etc/profiles/per-user/chouette/bin/google-chrome-stable}"
: "${SR_WEBGL_MODE:=on}"
: "${SR_CLEAN_JAR:=0}"
: "${SR_ADREWARD_NO_PROGRESS_WAIT_SEC:=30}"

export SOPS_AGE_KEY_FILE
export SR_HEADLESS
export SR_USE_XVFB
export SR_BROWSER_BIN
export SR_WEBGL_MODE
export SR_CLEAN_JAR
export SR_ADREWARD_NO_PROGRESS_WAIT_SEC

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$SCRIPT_DIR"

if [ ! -f "Env.enc.yml" ]; then
	echo "Error: Env.enc.yml is not found in $SCRIPT_DIR" >&2
	exit 1
fi

if [ ! -f "DBConfig.enc.yml" ]; then
	echo "Error: DBConfig.enc.yml is not found in $SCRIPT_DIR" >&2
	exit 1
fi

#
# nix-shell -p xorg.xvfb
#

# 実行ディレクトリーのベースを取得する
BASE_DIR=$(basename "$SCRIPT_DIR")

# ベースが"Chouette"でも"Titan"でもない場合はエラー
if [ "$BASE_DIR" != "Chouette" ] && [ "$BASE_DIR" != "Titan" ]; then
	echo "Error: The base directory must be 'Chouette' or 'Titan', but found: $BASE_DIR" >&2
	exit 1
fi

# 次の表にしたがって DISPALY_NUM を決定する
#             
#   $BASE_DIR   \  $Mission  "Daily"  "viewreward"  これら以外
#   "Chouette"                   90         91         92
#   "Titan"                      80         81         82
if [ "$BASE_DIR" = "Chouette" ]; then
	if [ "$mission" = "Daily" ]; then
		DISPLAY_NUM=90
	elif [ "$mission" = "viewreward" ]; then
		DISPLAY_NUM=91
	else
		DISPLAY_NUM=92
	fi
else # BASE_DIR = "Titan"
	if [ "$mission" = "Daily" ]; then
		DISPLAY_NUM=80
	elif [ "$mission" = "viewreward" ]; then
		DISPLAY_NUM=81
	else
		DISPLAY_NUM=82
	fi
fi

XVFB_PID=""

if [ "$SR_HEADLESS" = "1" ]; then
	# ヘッドレス実行時はXvfbを起動しない
	:
elif [ "$SR_USE_XVFB" = "1" ]; then
	# 仮想フレームバッファを使用する場合のみXvfbを起動する
	if ! command -v Xvfb >/dev/null 2>&1; then
		echo "Error: Xvfb command is not found." >&2
		exit 1
	fi
	Xvfb :$DISPLAY_NUM -screen 0 1920x1080x24 -ac +extension GLX +render -noreset &
	XVFB_PID=$!
	sleep 2
	export DISPLAY=:$DISPLAY_NUM
else
	# 非ヘッドレスかつXVFB未使用時はDISPLAY=:0で実行する
	export DISPLAY=:0
fi

# exec go run . "$mission" "$no_of_rooms" "$viewing_time" "$comment"
./srMission "$mission" "$no_of_rooms" "$viewing_time" "$comment"

if [ -n "$XVFB_PID" ]; then
	kill "$XVFB_PID"
fi
