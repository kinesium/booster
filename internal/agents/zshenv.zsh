# booster's .zshenv, the first file of its own that a zsh in booster reads. It
# makes the shell say when a command starts and when it finished (OSC 133).

# ZDOTDIR brought zsh here. It gets the user's value back, or none, so that zsh
# and this file read the user's own files from where they are.
if [[ -n ${BOOSTER_ZDOTDIR-} ]]; then
  ZDOTDIR=$BOOSTER_ZDOTDIR
else
  unset ZDOTDIR
fi
unset BOOSTER_ZDOTDIR

if [[ -o interactive ]]; then
  _booster_command_starts() { printf '\e]133;C\a' }
  _booster_command_finished() { printf '\e]133;D;%s\a' $? }
  typeset -ga preexec_functions precmd_functions
  preexec_functions+=(_booster_command_starts)
  precmd_functions+=(_booster_command_finished)
fi

if [[ -r ${ZDOTDIR-$HOME}/.zshenv ]]; then
  source ${ZDOTDIR-$HOME}/.zshenv
fi
