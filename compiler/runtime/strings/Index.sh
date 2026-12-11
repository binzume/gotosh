local s="$1" needle="$2"
if [ -z "$needle" ]; then
  echo 0
  return 0
fi
local tmp=${s#*"$needle"}
if [ "$tmp" = "$s" ]; then
  echo -1
  return 0
fi
echo $(( ${#s} - ${#tmp} - ${#needle} ))
