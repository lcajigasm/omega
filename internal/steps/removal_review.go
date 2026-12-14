package steps

// Removal and third-party update reviews (SEG-07).
//
// apt-autoremove, dnf-autoremove, brew-autoremove, yay, paru and pamac never
// change the system. Each one runs a preview that describes the transaction
// as normalised lines, and a shared driver decides what to show and when to
// stop:
//
//	remove     <name> <version> <origin>
//	upgrade    <name> <installed> <candidate> <origin>
//	depends    <name> <dependency>       a dependency not installed yet
//	script     <name> <what>             a script or build file to read first
//	kernel     <name>                    touches the running kernel
//	provider   <name> <from> <to>        the package changes origin
//	unexpected <what>                    an action the preview should not hold
//
// The driver previews twice and stops when either pass fails or reads an
// unknown format (exit 2), when the two passes differ (exit 4), and when the
// transaction touches the running kernel, changes a provider or holds an
// unexpected action (exit 3). It never prints a bulk command: the manual
// command it suggests names the packages it showed, so a transaction that
// grows later is shown again by the package manager instead of being applied.

// reviewDriver is the shared part. omega_preview is defined before it.
const reviewDriver = `omega_review() {
 first=$(omega_preview) || { echo 'Preview unavailable or in an unknown format: nothing changed, automation stops here' >&2; exit 2; }
 second=$(omega_preview) || { echo 'Second preview unavailable: nothing changed, automation stops here' >&2; exit 2; }
 first=$(printf '%s\n' "$first" | LC_ALL=C sort -u)
 second=$(printf '%s\n' "$second" | LC_ALL=C sort -u)
 if [ "$first" != "$second" ]; then echo 'The transaction changed between two previews: automation stops here' >&2; exit 4; fi
 if [ -z "$first" ]; then echo 'Nothing to review'; exit 0; fi
 printf '%s\n' "$first" | awk '
  $1=="remove" && NF==4 {print "Remove      " $2 " " $3 " (" $4 ")"; next}
  $1=="upgrade" && NF==5 {print "Upgrade     " $2 " " $3 " -> " $4 " (" $5 ")"; next}
  $1=="depends" && NF==3 {print "New dep     " $3 " for " $2; next}
  $1=="script" && NF==3 {print "Review      " $3 " of " $2; next}
  $1=="kernel" && NF==2 {print "KERNEL      " $2 " belongs to the running kernel"; next}
  $1=="provider" && NF==4 {print "PROVIDER    " $2 ": " $3 " -> " $4; next}
  $1=="unexpected" {$1=""; print "UNEXPECTED " $0; next}
  {print "UNKNOWN     " $0; bad=1}
  END {exit bad}' || { echo 'Unrecognised preview line: automation stops here' >&2; exit 2; }
 printf '%s\n' "$first" | cksum | awk '{print "Transaction fingerprint: " $1}'
 if printf '%s\n' "$first" | awk '$1=="kernel" || $1=="provider" || $1=="unexpected" {f=1} END {exit !f}'; then
  echo 'The transaction touches the running kernel, changes a provider or holds an unexpected action: automation stops here' >&2; exit 3
 fi
 names=$(printf '%s\n' "$first" | awk '($1=="remove" || $1=="upgrade") && !seen[$2]++ {printf "%s%s", s, $2; s=" "}')
 printf "Preview only, nothing changed. After reviewing, run $1\n" "$names"
}
`

// reviewCommand joins a preview with the driver. hint is a printf format
// with one %s for the package names; it must not hold single quotes.
func reviewCommand(preview, hint string) string {
	return "omega_preview() {\n" + preview + "\n:\n}\n" + reviewDriver + "omega_review '" + hint + "'"
}

// APT: the autoremove simulation. Remv/Purg lines must match the summary
// count; installs or upgrades inside an autoremove are unexpected.
const aptAutoremovePreview = `k=$(uname -r) || exit 1
plan=$(LC_ALL=C apt-get -s autoremove) || exit 1
rows=$(printf '%s\n' "$plan" | awk -v k="$k" '
 $1=="Remv" || $1=="Purg" {
  if ($2 !~ /^[a-z0-9][a-z0-9+.:-]*$/) {bad=1; next}
  v=$3; gsub(/^\[|\]$/, "", v); if (v=="") v="-"
  n++; print "remove", $2, v, ($1=="Purg" ? "dpkg-purge" : "dpkg")
  if (index($2, k)) print "kernel", $2
  next }
 $1=="Inst" {print "unexpected", "install", $2; next}
 /^[0-9]+ upgraded, [0-9]+ newly installed, [0-9]+ to remove/ {sum=1; want=$6; if ($1+0 || $3+0) print "unexpected", "upgrades-or-installs"}
 END {exit (bad || !sum || want+0 != n)}') || exit 1
[ -z "$rows" ] || printf '%s\n' "$rows"
printf '%s\n' "$rows" | while read -r kind name _; do
 [ "$kind" = remove ] || continue
 dpkg-query --control-path "$name" 2>/dev/null | sed -n -e 's/.*\.prerm$/prerm/p' -e 's/.*\.postrm$/postrm/p' | while read -r s; do echo "script $name $s"; done
done`

// DNF: repoquery gives the structured list; the declined transaction must
// remove exactly as many packages and hold nothing else.
const dnfAutoremovePreview = `k=$(uname -r) || exit 1
list=$(LC_ALL=C dnf -q repoquery --installed --unneeded --qf '%{name} %{evr} %{arch} %{from_repo}\n') || exit 1
plan=$(LC_ALL=C dnf --assumeno autoremove 2>&1)
case $? in
 0) printf '%s\n' "$plan" | awk '/^Nothing to do/ {f=1} END {exit !f}' || exit 1 ;;
 1) printf '%s\n' "$plan" | awk '/^Operation aborted/ {f=1} END {exit !f}' || exit 1 ;;
 *) exit 1 ;;
esac
want=$(printf '%s\n' "$plan" | awk '!w && /^ *Remov(e|ing):? +[0-9]+ +[Pp]ackages?/ {for (i=1; i<=NF; i++) if (!w && $i ~ /^[0-9]+$/) w=$i} END {print w+0}')
rows=$({ printf '%s\n' "$list"; echo '--plan--'; printf '%s\n' "$plan"; } | awk -v k="$k" -v want="${want:-0}" '
 /^--plan--$/ {inplan=1; next}
 !inplan && NF==0 {next}
 !inplan {
  if (NF != 4 || $1 !~ /^[A-Za-z0-9][A-Za-z0-9+._-]*$/) {bad=1; next}
  evr=$2; sub(/^[0-9]+:/, "", evr); n++
  print "remove", $1, evr "." $3, $4
  if (index($1 "-" evr "." $3, k)) print "kernel", $1
  next }
 /^(Installing|Upgrading|Downgrading|Reinstalling|Replacing|Obsoleting)/ {h=$1; sub(/:$/, "", h); print "unexpected", h}
 END {exit (bad || n != want+0)}') || exit 1
[ -z "$rows" ] || printf '%s\n' "$rows"
if command -v rpm >/dev/null; then
 printf '%s\n' "$rows" | while read -r kind name _; do
  [ "$kind" = remove ] || continue
  rpm -q --scripts "$name" 2>/dev/null | awk -v n="$name" '/^(preuninstall|postuninstall)/ && !f {f=1; print "script", n, "uninstall-scriptlet"}'
 done
fi`

// Homebrew: the dry run names every formula; the count in its header must
// match. Formulae from taps other than homebrew/core show their tap.
const brewAutoremovePreview = `plan=$(HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_ENV_HINTS=1 brew autoremove --dry-run) || exit 1
[ -n "$plan" ] || exit 0
printf '%s\n' "$plan" | awk '
 NR==1 {if ($0 !~ /^==> Would autoremove [0-9]+ unneeded formulae?:$/) {bad=1; exit} want=$4; next}
 NF==0 {next}
 /^[A-Za-z0-9@+._-]+(\/[A-Za-z0-9@+._-]+\/[A-Za-z0-9@+._-]+)?$/ {n++; o="homebrew/core"; if (split($0, p, "/")==3) o=p[1] "/" p[2]; print "remove", $0, "-", o; next}
 {bad=1; exit}
 END {exit (bad || n != want+0)}' || exit 1`

// Arch helpers share the analysis: running kernel by pkgbase or version,
// foreign packages now in a repository, AUR candidates that shadow a
// repository package, build files to read and dependencies not installed.
// rowsCmd sets rows to "<name> <installed> <candidate> <origin>" lines and
// infoCmd prints package information for the AUR names given after it.
// Names reach infoCmd through xargs: zsh, a common login shell, does not
// split an unquoted variable.
func archPreview(rowsCmd, infoCmd string) string {
	return `k=$(uname -r) || exit 1
base=$(cat "/usr/lib/modules/$k/pkgbase" 2>/dev/null)
sync=$(LC_ALL=C pacman -Sl) || exit 1
foreign=$(LC_ALL=C pacman -Qm); rc=$?
[ "$rc" -eq 0 ] || { [ "$rc" -eq 1 ] && [ -z "$foreign" ]; } || exit 1
` + rowsCmd + `
{ printf '%s\n' "$sync" | sed 's/^/S /'; printf '%s\n' "$foreign" | sed 's/^/F /'; printf '%s\n' "$rows" | sed 's/^/R /'; } | awk -v k="$k" -v base="$base" '
 function kv(s) {gsub(/[.-]/, ".", s); return s}
 NF<=1 {next}
 $1=="S" && NF>=4 {repo[$3]=$2; next}
 $1=="F" && NF==3 {nf++; fname[nf]=$2; foreign[$2]=1; next}
 $1=="R" && NF==5 {
  print "upgrade", $2, $3, $4, $5
  if ($5=="aur") print "script", $2, "PKGBUILD"
  if ($5=="aur" && ($2 in repo) && !seen[$2]++) print "provider", $2, "aur", repo[$2]
  if ($5!="aur" && ($2 in foreign) && !seen[$2]++) print "provider", $2, "foreign", $5
  if ($2==base || ($2 ~ /^linux/ && $2 !~ /(headers|docs|firmware)/ && index(kv(k), kv($3))==1)) print "kernel", $2
  next }
 {bad=1}
 END {
  for (i=1; i<=nf; i++) if ((fname[i] in repo) && !seen[fname[i]]++) print "provider", fname[i], "foreign", repo[fname[i]]
  exit bad
 }' || exit 1
aur=$(printf '%s\n' "$rows" | awk '$4=="aur" {printf "%s ", $1}')
[ -n "$aur" ] || exit 0
info=$(printf '%s\n' "$aur" | LC_ALL=C xargs ` + infoCmd + `) || exit 1
deps=$(printf '%s\n' "$info" | awk -v want="$aur" '
 BEGIN {n=split(want, w, " "); for (i=1; i<=n; i++) need[w[i]]=1}
 /^Name *:/ {pkg=$3; got[pkg]=1; cur=0; next}
 /^(Depends On|Make Deps|Make Dependencies|Check Deps|Check Dependencies) *:/ {cur=1; sub(/^[^:]*:/, ""); for (i=1; i<=NF; i++) if ($i!="None") print pkg, $i; next}
 /^[ \t]/ && cur {for (i=1; i<=NF; i++) if ($i!="None") print pkg, $i; next}
 {cur=0}
 END {for (p in need) if (!(p in got)) exit 1}') || exit 1
printf '%s\n' "$deps" | while read -r pkg dep; do
 [ -n "$dep" ] || continue
 pacman -T "$dep" >/dev/null 2>&1 || echo "depends $pkg $dep"
done`
}

// yay and paru list AUR updates as "name installed -> candidate". They exit
// 1 with nothing to list; anything else they print is an unknown format.
func aurRows(helper string) string {
	return `ups=$(LC_ALL=C ` + helper + ` -Qua); rc=$?
[ "$rc" -eq 0 ] || { [ "$rc" -eq 1 ] && [ -z "$ups" ]; } || exit 1
rows=$(printf '%s\n' "$ups" | awk '
 NF==0 {next}
 NF==4 && $3=="->" && $1 ~ /^[a-z0-9@_+][a-z0-9@._+-]*$/ {print $1, $2, $4, "aur"; next}
 NF==5 && $3=="->" && tolower($5)=="[ignored]" {next}
 {bad=1}
 END {exit bad}') || exit 1`
}

// pamac lists repository and AUR updates under a counted header and exits
// 100 when there are updates.
const pamacRows = `ups=$(LC_ALL=C pamac checkupdates -a); rc=$?
case "$rc" in 0|100) ;; *) exit 1 ;; esac
rows=$(printf '%s\n' "$ups" | awk '
 NF==0 {next}
 /^Your system is up[ -]to[ -]date/ {none=1; next}
 /^[0-9]+ available updates?:$/ {want=$1; next}
 NF==5 && $3=="->" && $1 ~ /^[a-z0-9@_+][a-z0-9@._+-]*$/ {n++; o=$5; if (tolower(o)=="aur") o="aur"; print $1, $2, $4, o; next}
 {bad=1}
 END {exit (bad || (none && n) || (!none && (want=="" || want+0 != n)))}') || exit 1`

var (
	aptAutoremoveReview = reviewCommand(aptAutoremovePreview, "as root: apt-get remove %s (an explicit list, so apt shows any change again)")
	dnfAutoremoveReview = reviewCommand(dnfAutoremovePreview, "as root: dnf remove %s (an explicit list, so dnf shows any change again)")
	brewAutoremove      = reviewCommand(brewAutoremovePreview, "brew uninstall --formula %s (it refuses formulae something still needs)")
	yayReview           = reviewCommand(archPreview(aurRows("yay"), "yay -Si"), "yay -S %s, reading every PKGBUILD diff it shows")
	paruReview          = reviewCommand(archPreview(aurRows("paru"), "paru -Si"), "paru -S %s, reading every PKGBUILD it shows")
	pamacReview         = reviewCommand(archPreview(pamacRows, "pamac info -a"), "pamac upgrade -a, reading the build files of %s")
)
