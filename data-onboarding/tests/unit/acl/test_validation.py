import pytest

from data_onboarding.acl.acl import (
    AclMapping,
    AclRule,
    ChannelNameMatch,
    Group,
    GroupHierarchy,
    PathPrefixMatch,
    ProjectKeyMatch,
)
from data_onboarding.acl.validation import PolicyValidationError, validate_policy

@pytest.fixture
def valid_hierarchy() -> GroupHierarchy:
    return GroupHierarchy(
        mode="inherit",
        always_granted=["grp_all"],
        groups={
            "grp_quarantine": Group(level=0, label="Quarantine", inherits=[]),
            "grp_all": Group(level=1, label="All Employees", inherits=[]),
            "grp_support": Group(level=2, label="Support", inherits=[]),
            "grp_managers": Group(level=3, label="Managers", inherits=["grp_support"]),
            "grp_eng": Group(level=3, label="Engineering", inherits=[]),
        },
        role_claim_to_group={
            "support": "grp_support",
            "managers": "grp_managers",
            "eng": "grp_eng",
        },
    )


@pytest.fixture
def valid_mapping() -> AclMapping:
    return AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_s3_eng",
                source_system="s3",
                match=PathPrefixMatch(value="/data/eng/"),
                allowed_groups=["grp_eng"],
            ),
            AclRule(
                id="r_slack_support",
                source_system="slack",
                match=ChannelNameMatch(values=["support-t1"]),
                allowed_groups=["grp_support"],
            ),
            AclRule(
                id="r_jira_ops",
                source_system="jira",
                match=ProjectKeyMatch(values=["OPS"]),
                allowed_groups=["grp_managers"],
            ),
        ],
    )


def test_valid_policy_passes(
    valid_mapping: AclMapping, valid_hierarchy: GroupHierarchy
) -> None:
    validate_policy(valid_mapping, valid_hierarchy)


def test_quarantine_group_constraints(valid_mapping: AclMapping) -> None:
    # Missing quarantine group in hierarchy.groups
    missing_q = GroupHierarchy(
        mode="inherit",
        always_granted=["grp_all"],
        groups={"grp_all": Group(level=1, label="All", inherits=[])},
        role_claim_to_group={},
    )
    with pytest.raises(PolicyValidationError, match="missing from hierarchy"):
        validate_policy(valid_mapping, missing_q)

    # Quarantine in always_granted
    q_in_always = GroupHierarchy(
        mode="inherit",
        always_granted=["grp_all", "grp_quarantine"],
        groups={
            "grp_quarantine": Group(level=0, label="Quarantine", inherits=[]),
            "grp_all": Group(level=1, label="All", inherits=[]),
        },
        role_claim_to_group={},
    )
    with pytest.raises(PolicyValidationError, match="cannot be always_granted"):
        validate_policy(q_in_always, q_in_always)

    # Quarantine mapped from a role claim
    q_in_roles = GroupHierarchy(
        mode="inherit",
        always_granted=["grp_all"],
        groups={
            "grp_quarantine": Group(level=0, label="Quarantine", inherits=[]),
            "grp_all": Group(level=1, label="All", inherits=[]),
        },
        role_claim_to_group={"bad_role": "grp_quarantine"},
    )
    with pytest.raises(PolicyValidationError, match="mapped from a role"):
        validate_policy(valid_mapping, q_in_roles)

    # Group inherits from quarantine
    q_inherited = GroupHierarchy(
        mode="inherit",
        always_granted=["grp_all"],
        groups={
            "grp_quarantine": Group(level=0, label="Quarantine", inherits=[]),
            "grp_all": Group(level=1, label="All", inherits=[]),
            "grp_bad": Group(level=2, label="Bad", inherits=["grp_quarantine"]),
        },
        role_claim_to_group={},
    )
    with pytest.raises(PolicyValidationError, match="inherits from quarantine"):
        validate_policy(valid_mapping, q_inherited)


def test_undefined_always_granted_and_parent_groups(valid_mapping: AclMapping) -> None:
    bad_always = GroupHierarchy(
        mode="inherit",
        always_granted=["grp_missing_base"],
        groups={
            "grp_quarantine": Group(level=0, label="Quarantine", inherits=[]),
        },
        role_claim_to_group={},
    )
    with pytest.raises(PolicyValidationError, match="not defined in hierarchy"):
        validate_policy(valid_mapping, bad_always)

    bad_parent = GroupHierarchy(
        mode="inherit",
        always_granted=["grp_all"],
        groups={
            "grp_quarantine": Group(level=0, label="Quarantine", inherits=[]),
            "grp_all": Group(level=1, label="All", inherits=[]),
            "grp_child": Group(level=2, label="Child", inherits=["grp_ghost_parent"]),
        },
        role_claim_to_group={},
    )
    with pytest.raises(PolicyValidationError, match="inherits from undefined"):
        validate_policy(valid_mapping, bad_parent)


def test_inheritance_cycle_raises(valid_mapping: AclMapping) -> None:
    cyclic = GroupHierarchy(
        mode="inherit",
        always_granted=["grp_all"],
        groups={
            "grp_quarantine": Group(level=0, label="Quarantine", inherits=[]),
            "grp_all": Group(level=1, label="All", inherits=[]),
            "grp_a": Group(level=2, label="A", inherits=["grp_b"]),
            "grp_b": Group(level=3, label="B", inherits=["grp_a"]),
        },
        role_claim_to_group={},
    )
    with pytest.raises(PolicyValidationError, match="Inheritance cycle detected"):
        validate_policy(valid_mapping, cyclic)


def test_rule_validation_errors(valid_hierarchy: GroupHierarchy) -> None:
    # Duplicate rule ID
    dup_ids = AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_dup",
                source_system="s3",
                match=PathPrefixMatch(value="/a/"),
                allowed_groups=["grp_eng"],
            ),
            AclRule(
                id="r_dup",
                source_system="s3",
                match=PathPrefixMatch(value="/b/"),
                allowed_groups=["grp_eng"],
            ),
        ],
    )
    with pytest.raises(PolicyValidationError, match="Duplicate rule ID"):
        validate_policy(dup_ids, valid_hierarchy)

    # Rule grants quarantine group
    grants_q = AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_q",
                source_system="s3",
                match=PathPrefixMatch(value="/q/"),
                allowed_groups=["grp_quarantine"],
            )
        ],
    )
    with pytest.raises(PolicyValidationError, match="grants quarantine group"):
        validate_policy(grants_q, valid_hierarchy)

    # Rule references undefined group
    undef_grp = AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_undef",
                source_system="s3",
                match=PathPrefixMatch(value="/u/"),
                allowed_groups=["grp_does_not_exist"],
            )
        ],
    )
    with pytest.raises(PolicyValidationError, match="undefined group"):
        validate_policy(undef_grp, valid_hierarchy)

    # Incompatible match type for source_system
    bad_match = AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_mismatch",
                source_system="slack",
                match=PathPrefixMatch(value="/wrong/"),
                allowed_groups=["grp_eng"],
            )
        ],
    )
    with pytest.raises(PolicyValidationError, match="incompatible with source"):
        validate_policy(bad_match, valid_hierarchy)

    # Root '/' path prefix forbidden
    root_path = AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_root",
                source_system="sharepoint",
                match=PathPrefixMatch(value="/"),
                allowed_groups=["grp_all"],
            )
        ],
    )
    with pytest.raises(PolicyValidationError, match="cannot be root '/'"):
        validate_policy(root_path, valid_hierarchy)


def test_rule_shadowing_path_channel_and_project(
    valid_hierarchy: GroupHierarchy,
) -> None:
    # Path prefix shadowed by earlier broader prefix on same source
    shadowed_path = AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_broad_s3",
                source_system="s3",
                match=PathPrefixMatch(value="/reports/"),
                allowed_groups=["grp_managers"],
            ),
            AclRule(
                id="r_narrow_s3",
                source_system="s3",
                match=PathPrefixMatch(value="/reports/2026/"),
                allowed_groups=["grp_eng"],
            ),
        ],
    )
    with pytest.raises(PolicyValidationError, match="shadowed by prior rule"):
        validate_policy(shadowed_path, valid_hierarchy)

    # Channel subset shadowed by earlier broader channel list
    shadowed_slack = AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_broad_slack",
                source_system="slack",
                match=ChannelNameMatch(values=["general", "random"]),
                allowed_groups=["grp_support"],
            ),
            AclRule(
                id="r_narrow_slack",
                source_system="slack",
                match=ChannelNameMatch(values=["general"]),
                allowed_groups=["grp_eng"],
            ),
        ],
    )
    with pytest.raises(PolicyValidationError, match="shadowed by prior rule"):
        validate_policy(shadowed_slack, valid_hierarchy)

    # Project key subset shadowed by earlier broader project list
    shadowed_jira = AclMapping(
        version="1.0.0",
        rules=[
            AclRule(
                id="r_broad_jira",
                source_system="jira",
                match=ProjectKeyMatch(values=["ENG", "OPS"]),
                allowed_groups=["grp_managers"],
            ),
            AclRule(
                id="r_narrow_jira",
                source_system="jira",
                match=ProjectKeyMatch(values=["OPS"]),
                allowed_groups=["grp_eng"],
            ),
        ],
    )
    with pytest.raises(PolicyValidationError, match="shadowed by prior rule"):
        validate_policy(shadowed_jira, valid_hierarchy)