#!/bin/bash
set -euo pipefail
self="$(readlink -f "$0")"
cd "$(dirname "$0")/.."
stages=(ma3335 ma3337 ma3338 ma3339 ma3340 ma3342 ma3343 ma3344 ma3345 lr910 ma3347 ma3348 ma3349 ma3352 ma3354 ma3357 ma3358 ma3359 ma3360 ma3362 ma3365 ma3366 ma3367 lr912 ma3368 ma3369 ma3370 ma3371 lr914 ma3372 lr915 ma3373 ma3374 ma3375 ma3376 ma3377 ma3378 ma3379 ma3380 ma3381 ma3382 ma3383 ma3384 ma3385 ma3386 ma3388 ma3389 ma3390 ma3391 ma3392 ma3393 ma3394 ma3396 ma3397 ma3398 ma3399 ma3400 ma3401 ma3402 ma3403 ma3405 ma3406 ma3407 ma3408 ma3410 ma3411 ma3412 ma3413 ma3414 ma3415 ma3416 ma3417 ma3418 ma3419 ma3420 ma3421 ma3422 ma3423 ma3424 ma3425 ma3426 ma3427 ma3428 ma3429 ma3430 ma3431 ma3432 ma3433 ma3434 ma3435 ma3437 ma3438 ma3439 ma3440 ma3441 ma3442 ma3443 ma3446 ma3447 ma3448 ma3449 ma3450 ma3451 ma3452 ma3453 ma3454 ma3455 ma3456 ma3457 ma3458 ma3461 ma3462 ma3463 ma3464 ma3465 ma3469 ma3470 ma3472 ma3475 ma3476 ma3478 ma3479 ma3481 ma3484 ma3486 ma3487 ma3492 ma3494 ma3496 ma3498 ma3500 ma3502 ma3506 ma3508 ma3510 ma3512 ma3516 ma3518 ma3520 ma3522 ma3524 ma3528 ma3530 ma3533 ma3536 ma3540 ma3542 ma3548 ma3550 ma3552 ma3554 ma3558 ma3562 ma3566 ma3570 ma3572 ma3576 ma3578 ma3580 ma3582 ma3584 ma3588 ma3590 ma3586 ma3592 ma3594 ma3598 ma3600 ma3604 ma3606 ma3610 ma3612 ma3614 ma3616 ma3618 ma3608 ma3620 ma3624 ma3626 ma3628 ma3632 ma3622 ma3630 ma3634 ma3636 ma3640 ma3642 ma3644 ma3646 ma3648 ma3652 ma3654 ma3656 ma3650 ma3658 ma3660 ma3662 ma3664 lr934 ma3666 ma3668 ma3670 ma3672 ma3674 ma3676 ma3678 ma3680 ma3682 ma3684 ma3686 ma3688 ma3690 ma3694 ma3692 ma3696 ma3698 ma3702 ma3704 ma3706 ma3708 ma3710 ma3712 ma3716 ma3714 ma3718 ma3720 ma3722 ma3724 ma3726 ma3728 ma3732 ma3734 ma3736 ma3740 ma3742 ma3744 ma3746 ma3748 ma3752 ma3754 ma3756 ma3758 ma3760 ma3762 ma3764 ma3766 ma3768 ma3770 ma3772 ma3774 ma3776 ma3778 ma3780 ma3782 ma3784 ma3786 ma3788 ma3790 ma3792 ma3794 ma3798 ma3800 ma3802 ma3804 ma3806 ma3808 ma3810 ma3812 ma3814 ma3816 ma3818 ma3820 ma3822 ma3824 ma3826 ma3828 ma3830 ma3832 ma3834 ma3836 ma3838 ma3840 ma3842 ma3844 ma3846 ma3848 ma3850 ma3852 ma3854 ma3856 ma3858 ma3860 ma3862 ma3864 ma3866 ma3868 ma3870 ma3872 ma3874 ma3876 ma3878 ma3882 ma3884 ma3886 ma3888 ma3890 ma3892 ma3894 ma3896 ma3898 ma3900 ma3902 ma3904 ma3906 ma3908 ma3910 ma3912 ma3914 ma3916 ma3918 ma3920 ma3922 ma3924 ma3926 ma3928 ma3930 ma3932 ma3934 ma3936 lr950 ma3938 lr951 ma3940 ma3942 ma3944 ma3946 ma3948 ma3950 ma3952 ma3954 ma3956 ma3958 ma3960 ma3962 ma3964 lr956 ma3966 ma3968 ma3970 ma3972 ma3974 ma3976 lr958 ma3978 ma3980 ma3982 ma3984 ma3986 ma3988 ma3990 ma3992 ma3994 lr960 ma3996 ma4000 ma4002 ma4004 ma4006 ma4008 ma4010 lr964 ma4012 ma4014 ma4016 ma4018 ma4020 ma4022 ma4024 ma4026 ma4028 ma4030 ma4032 ma4034 ma4036 ma4038 ma4040 ma4042 ma4046 ma4048 ma4050 ma4052 ma4054 ma4056 ma4058 ma4060 ma4062 ma4064 ma4066 ma4068 ma4070 ma4072 ma4074 ma4076 ma4078 ma4080 ma4082 ma4084 ma4086 ma4088 ma4090 ma4092 ma4094 ma4096 ma4098 ma4100 ma4102 ma4104 ma4106 ma4108 ma4110 ma4112 ma4114 ma4116 ma4118 ma4120 ma4122 ma4124 ma4128 ma4130 ma4132 ma4134 ma4136 ma4138 ma4140 ma4142 ma4144 ma4146 ma4148 ma4150 ma4152 ma4154 ma4156 ma4158 ma4160 ma4162 ma4164 ma4166 ma4168 ma4170 ma4172 ma4174 ma4176 ma4177 ma4178 ma4182 ma4184 ma4185 ma4186 ma4188 ma4190 ma4192 ma4194 ma4196 ma4198 ma4202 ma4204 ma4206 ma4208 lr1012 ma4210 ma4212 lr1014 ma4216 ma4218 lr1018 ma4220 ma4222 ma4224 ma4226 ma4230 ma4232 ma4234 ma4236 ma4238 ma4244 ma4246 ma4248 ma4250 ma4252 ma4254 ma4256 ma4258 ma4260 ma4262 ma4266 ma4268 ma4270 ma4272 ma4276 ma4278 ma4282 ma4284 ma4286 ma4288 ma4290 ma4292 ma4294 ma4296 ma4298 ma4300 ma4302 ma4304 ma4306 ma4308 ma4310 ma4312 ma4314 ma4316 ma4318 ma4320 ma4322 ma4324 ma4326 ma4328 ma4330 ma4332 ma4334 ma4336 ma4338 ma4340 ma4342 ma4344 ma4346 ma4348 ma4350 ma4352 ma4354 ma4356 ma4358 ma4360 lr1050 ma4362)
declared_stages=("${stages[@]}")
scope="${2:---all}"
case "$scope" in
--all) ;;
--df103)
    selected=()
    for stage in "${stages[@]}"; do
        if [[ "$stage" =~ ^ma[0-9]+$ ]] && (( ${stage#ma} >= 3335 && ${stage#ma} < 3382 ));then
            selected+=("$stage")
        elif [[ "$stage" =~ ^lr[0-9]+$ ]] && (( ${stage#lr} >= 910 && ${stage#lr} < 917 ));then
            selected+=("$stage")
        fi
    done
    stages=("${selected[@]}")
    ;;
--df104105)
    selected=()
    for stage in "${stages[@]}"; do
        if [[ "$stage" =~ ^ma[0-9]+$ ]] && (( ${stage#ma} >= 3382 ));then
            selected+=("$stage")
        elif [[ "$stage" =~ ^lr[0-9]+$ ]] && (( ${stage#lr} >= 934 ));then
            selected+=("$stage")
        fi
    done
    stages=("${selected[@]}")
    ;;
*) echo "Use --status or --run with optional --df103 or --df104105" >&2;exit 2;;
esac
done_stage() { [[ -f "$1/run.exit" && "$(cat "$1/run.exit")" == 0 ]] && { [[ "$1" != ma3390 ]] || [[ -f "$1/pricing.exit" && "$(cat "$1/pricing.exit")" == 0 ]]; }; }
case "${1:---run}" in
--status)
    for stage in "${stages[@]}";do
        if done_stage "$stage";then status=complete
        elif [[ -f "$stage/HOLD.md" ]];then status=held-for-evidence
        elif compgen -G "$stage/raw/*.attempt.*" >/dev/null;then status=unfinished-with-attempt
        else status=pending;fi
        printf '%s %s\n' "$stage" "$status"
    done
    exit 0;;
--run) ;;
*) echo "Use --status or --run" >&2;exit 2;;
esac
exec 8>resume-df103-current.lock
flock -n 8 || { echo "DF103 resume already running"; exit 0; }
bash run-tools/bootstrap-df103-go.sh
if [[ "$scope" != --df104105 ]] && [[ ! -f ma3335/upstream/zeros3.go || "$(git hash-object ma3335/upstream/zeros3.go)" != cb73ae26516bdb211defa9fbf6a6aaee7f7b907b ]];then
    python3 ma3335/hydrate.py
fi
# A successful native marker doesn't mean its derived checkout was persisted.
# Restore the owner source without rerunning the successful qualification.
if [[ "$scope" != --df103 ]] && [[ ! -f ma3382/upstream/zeros3.go || "$(git hash-object ma3382/upstream/zeros3.go)" != 379e2843c58b26c3a97af3799f458a923bb302ab ]];then
    python3 ma3382/hydrate.py
fi
# A still-running audit can append successors after this wrapper
# started. Accept only a strict append to the original roster and
# only names in the requested scope. Never replay an attempted stage
# merely because an independent one was appended.
refresh_appended_stages() {
    local line stage i
    local -a updated=()
    local -A seen=()
    stages=()
    line=$(sed -n 's/^stages=(\(.*\))$/\1/p' "$self")
    if [[ -z "$line" ]];then return;fi
    read -ra updated <<< "$line"
    if (( ${#updated[@]} <= ${#declared_stages[@]} )); then return; fi
    for ((i=0;i<${#declared_stages[@]};i++));do
        if [[ "${updated[i]}" != "${declared_stages[i]}" ]];then return;fi
        seen["${declared_stages[i]}"]=1
    done
    for ((i=${#declared_stages[@]};i<${#updated[@]};i++));do
        stage=${updated[i]}
        if [[ ! "$stage" =~ ^(ma|lr)[1-9][0-9]*$ ]];then stages=();return;fi
        if [[ -v seen[$stage] ]];then continue;fi
        seen["$stage"]=1
        case "$scope" in
          --all) stages+=("$stage");;
          --df104105)
            if [[ "$stage" =~ ^ma ]] && (( ${stage#ma} >= 3382 ));then stages+=("$stage")
            elif [[ "$stage" =~ ^lr ]] && (( ${stage#lr} >= 934 ));then stages+=("$stage");fi;;
          --df103)
            if [[ "$stage" =~ ^ma ]] && (( ${stage#ma} >= 3335 && ${stage#ma} < 3382 ));then stages+=("$stage")
            elif [[ "$stage" =~ ^lr ]] && (( ${stage#lr} >= 910 && ${stage#lr} < 917 ));then stages+=("$stage");fi;;
        esac
    done
    declared_stages=("${updated[@]}")
}
had_hard_failure=0
failed_stages=()
while (( ${#stages[@]} )); do
    for stage in "${stages[@]}";do
        if done_stage "$stage";then continue;fi
        if [[ -f "$stage/HOLD.md" ]];then
            printf 'Held for evidence: %s\n' "$stage"
            continue
        fi
        printf 'Resume %s at %s\n' "$stage" "$(date -u +%FT%TZ)"
        stage_rc=0
        bash "$stage/run.sh" || stage_rc=$?
        if (( stage_rc != 0 )) || ! done_stage "$stage"; then
            printf 'Unfinished: %s (exit %d)\n' "$stage" "$stage_rc" >&2
            if (( stage_rc != 0 )) && done_stage "$stage"; then
                had_hard_failure=1
            else
                failed_stages+=("$stage")
            fi
        fi
    done
    refresh_appended_stages
done
remaining=$had_hard_failure
for incomplete in "${failed_stages[@]}"; do
    if done_stage "$incomplete"; then
        printf 'Recovered during this run: %s\n' "$incomplete"
    else
        printf 'Still unfinished: %s\n' "$incomplete" >&2
        remaining=1
    fi
done
exit "$remaining"
