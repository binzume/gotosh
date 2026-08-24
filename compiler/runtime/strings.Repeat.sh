local s="$1" count="$2"
while [ "$count" -gt 0 ]; do
  printf '%s' "$s"
  count=$((count - 1))
done
printf '\n'
