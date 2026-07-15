#!/usr/bin/env sh

verification_cleanup_complete=0

verification_cleanup_once() {
  cleanup_status=$1
  if [ "$verification_cleanup_complete" -eq 1 ]; then
    return 0
  fi
  verification_cleanup_complete=1
  cleanup "$cleanup_status"
}

verification_exit_with_status() {
  requested_status=$1
  trap - EXIT HUP INT TERM
  set +e
  verification_cleanup_once "$requested_status"
  cleanup_status=$?
  if [ "$requested_status" -ne 0 ]; then
    exit "$requested_status"
  fi
  exit "$cleanup_status"
}

verification_install_signal_handlers() {
  trap 'verification_exit_with_status "$?"' EXIT
  trap 'verification_exit_with_status 129' HUP
  trap 'verification_exit_with_status 130' INT
  trap 'verification_exit_with_status 143' TERM
}
