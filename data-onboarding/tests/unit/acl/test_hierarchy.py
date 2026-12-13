
import pytest
import yaml

from data_onboarding.acl.acl import Group, GroupHierarchy, UserContext
from data_onboarding.acl.hierarchy import GroupResolver


HIERARCHY_YAML = """
mode: inherit
always_granted:
  - grp_all
groups:
  grp_quarantine:
    level: 0
    label: Quarantine Group
    inherits: []

  grp_all:
    level: 1
    label: All Employees
    inherits: []

  grp_tier1_support:
    level: 2
    label: Tier 1 Support
    inherits: []

  grp_account_managers:
    level: 3
    label: Account Managers
    inherits:
      - grp_tier1_support

  grp_directors:
    level: 4
    label: Directors
    inherits:
      - grp_account_managers

  grp_c_suite:
    level: 5
    label: C Suite
    inherits:
      - grp_directors

role_claim_to_group:
  tier1_support: grp_tier1_support
  account_managers: grp_account_managers
  directors: grp_directors
  c_suite: grp_c_suite
"""

@pytest.fixture
def hierarchy() -> GroupHierarchy:
    data = yaml.safe_load(HIERARCHY_YAML)
    return GroupHierarchy.model_validate(data)

@pytest.fixture
def resolver(hierarchy: GroupHierarchy) -> GroupResolver:
    return GroupResolver(hierarchy=hierarchy, quarantine_group="grp_quarantine")

def test_hierarchy_loads_from_yaml(hierarchy: GroupHierarchy) -> None:
    assert hierarchy.mode == "inherit"
    assert hierarchy.always_granted == ["grp_all"]
    assert hierarchy.groups["grp_c_suite"].level == 5
    assert hierarchy.groups["grp_c_suite"].inherits == ["grp_directors"]
    assert hierarchy.role_claim_to_group["directors"] == "grp_directors"


def test_transitive_inheritance_chain_per_role(resolver: GroupResolver) -> None:
    assert resolver.groups_for_role("tier1_support") == frozenset(
        {"grp_all", "grp_tier1_support"}
    )
    assert resolver.groups_for_role("account_managers") == frozenset(
        {"grp_all", "grp_tier1_support", "grp_account_managers"}
    )
    assert resolver.groups_for_role("directors") == frozenset(
        {"grp_all", "grp_tier1_support", "grp_account_managers", "grp_directors"}
    )
    assert resolver.groups_for_role("c_suite") == frozenset(
        {
            "grp_all",
            "grp_tier1_support",
            "grp_account_managers",
            "grp_directors",
            "grp_c_suite",
        }
    )

def test_quarantine_group_is_excluded_from_resolution(resolver: GroupResolver) -> None:
    assert resolver.groups_for_group("grp_quarantine") == frozenset()
    assert "grp_quarantine" not in resolver.groups_for_role("c_suite")

def test_explicit_mode_disables_inheritance() -> None:
    data = yaml.safe_load(HIERARCHY_YAML)
    data["mode"] = "explicit"
    explicit_hierarchy = GroupHierarchy.model_validate(data)
    explicit_resolver = GroupResolver(explicit_hierarchy)

    assert explicit_resolver.groups_for_role("c_suite") == frozenset(
        {"grp_all", "grp_c_suite"}
    )
    assert explicit_resolver.groups_for_role("tier1_support") == frozenset(
        {"grp_all", "grp_tier1_support"}
    )

def test_unknown_group_and_unmapped_role_return_empty_frozenset(
    resolver: GroupResolver,
) -> None:
    assert resolver.groups_for_group("grp_nonexistent") == frozenset()
    assert resolver.groups_for_role("unknown_role") == frozenset()

def test_build_user_context_success_and_failure(resolver: GroupResolver) -> None:
    ctx = resolver.build_user_context(
        user_id="usr_42",
        org_id="org_acme",
        role_claim="account_managers",
    )
    assert isinstance(ctx, UserContext)
    assert ctx.user_id == "usr_42"
    assert ctx.org_id == "org_acme"
    assert ctx.groups == frozenset(
        {"grp_all", "grp_tier1_support", "grp_account_managers"}
    )

    with pytest.raises(ValueError, match="No valid groups resolved"):
        resolver.build_user_context(
            user_id="usr_99",
            org_id="org_acme",
            role_claim="intern_unmapped",
        )

def test_cyclic_inheritance_does_not_loop_infinitely() -> None:
    cyclic_hierarchy = GroupHierarchy(
        mode="inherit",
        always_granted=["grp_all"],
        groups={
            "grp_all": Group(level=1, label="All", inherits=[]),
            "grp_a": Group(level=2, label="A", inherits=["grp_b"]),
            "grp_b": Group(level=3, label="B", inherits=["grp_a"]),
        },
        role_claim_to_group={"a": "grp_a"},
    )
    cyclic_resolver = GroupResolver(cyclic_hierarchy)

    assert cyclic_resolver.groups_for_role("a") == frozenset(
        {"grp_all", "grp_a", "grp_b"}
    )