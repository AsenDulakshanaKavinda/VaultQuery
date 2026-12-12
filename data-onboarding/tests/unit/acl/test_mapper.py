from pathlib import Path
from unittest.mock import patch

import pytest
import yaml

from data_onboarding.acl import mapper
from data_onboarding.acl.acl import (
    HINT_CHANNEL,
    HINT_PATH,
    HINT_PROJECT,
    AclRule,
    ChannelNameMatch,
    PathPrefixMatch,
    ProjectKeyMatch,
)
from data_onboarding.acl.mapper import AclDecision, AclMapper


@pytest.fixture
def bucket_settings(monkeypatch: pytest.MonkeyPatch) -> None:
    from data_onboarding.acl import mapper as mapper_module

    monkeypatch.setattr(mapper_module.settings.secrets, "minio_bucket", "company-lake")


def test_path_prefix_matching_s3_and_sharepoint(bucket_settings: None) -> None:
    # test that path prefix matching works for both S3 and SharePoint source systems,
    # and that the correct rule is applied based on the source system and path.
    rules = [
        AclRule(
            id="rule_s3_legal",
            source_system="s3",
            match=PathPrefixMatch(value="/legal/contracts/"),
            allowed_groups=["grp_legal"],
        ),
        AclRule(
            id="rule_sp_hr",
            source_system="sharepoint",
            match=PathPrefixMatch(value="/sites/hr/policies"),
            allowed_groups=["grp_hr", "grp_people_ops"],
        ),
    ]
    mapper = AclMapper(rules=rules)

    s3_decision = mapper.map(
        "s3",
        {HINT_PATH: "company-lake/legal/contracts/2026/nda.pdf"},
    )
    assert s3_decision == AclDecision(
        allowed_groups=("grp_legal",),
        rule_id="rule_s3_legal",
    )
    assert s3_decision.quarantined is False

    sp_decision = mapper.map(
        "sharepoint",
        {HINT_PATH: "/sites/hr/policies/remote-work.docx"},
    )
    assert sp_decision == AclDecision(
        allowed_groups=("grp_hr", "grp_people_ops"),
        rule_id="rule_sp_hr",
    )

    # Different source system with the same path must not match
    wrong_source = mapper.map("s3", {HINT_PATH: "/sites/hr/policies/remote-work.docx"})
    assert wrong_source.quarantined is True


def test_channel_and_project_matching(bucket_settings: None) -> None:
    # test that channel name matching works for Slack and project key matching works for Jira,
    # and that the correct rule is applied based on the source system and hint values.
    rules = [
        AclRule(
            id="slack-public",
            source_system="slack",
            match=ChannelNameMatch(values=["announcements"]),
            allowed_groups=["grp_all"],
        ),
        AclRule(
            id="jira-it",
            source_system="jira",
            match=ProjectKeyMatch(values=["IT"]),
            allowed_groups=["grp_all"],
        ),
    ]
    mapper = AclMapper(rules=rules)

    slack_decision = mapper.map("slack", {HINT_CHANNEL: "#announcements"})
    assert slack_decision == AclDecision(
        allowed_groups=("grp_all",),
        rule_id="slack-public",
    )

    jira_decision = mapper.map("jira", {HINT_PROJECT: "IT"})
    assert jira_decision == AclDecision(
        allowed_groups=("grp_all",),
        rule_id="jira-it",
    )


def test_rule_priority_order_first_match_wins(bucket_settings: None) -> None:
    # test that when multiple rules could match, the first matching rule in the list is applied,
    # and that the allowed groups from that rule are returned in the decision.
    rules = [
        AclRule(
            id="sp-public-sops",
            source_system="sharepoint",
            match=PathPrefixMatch(value="/SharePoint/Operations/Hubs/"),
            allowed_groups=["grp_all"],
        ),
        AclRule(
            id="s3-secure-vault-csuite",
            source_system="s3",
            match=PathPrefixMatch(value="/S3/secure-vault/c-suite/"),
            allowed_groups=["grp_c_suite"],
        ),
        AclRule(
            id="jira-it",
            source_system="jira",
            match=ProjectKeyMatch(values=["IT"]),
            allowed_groups=["grp_all"],
        ),
    ]

    mapper = AclMapper(rules=rules)

    s3_decision = mapper.map("s3", {HINT_PATH: "/S3/secure-vault/c-suite/sample.pdf"})
    assert s3_decision == AclDecision(
        allowed_groups=("grp_c_suite",),
        rule_id="s3-secure-vault-csuite",
    )

    jira_decision = mapper.map("jira", {HINT_PROJECT: "IT"})
    assert jira_decision == AclDecision(
        allowed_groups=("grp_all",),
        rule_id="jira-it",
    )


def test_quarantine_fallback_on_unmatched_or_missing_hint(
    bucket_settings: None,
) -> None:
    # test that when no rules match or when the required hint key is missing, the decision falls back to the quarantine group.
    rules = [
        AclRule(
            id="s3-secure-vault-csuite",
            source_system="s3",
            match=PathPrefixMatch(value="/S3/secure-vault/c-suite/"),
            allowed_groups=["grp_c_suite"],
        ),
    ]

    mapper = AclMapper(rules=rules, quarantine_group="grp_quarantine")

    # unmatched channel
    unmatched = mapper.map("s3", {HINT_PATH: "random"})
    assert unmatched == AclDecision(allowed_groups=("grp_quarantine",), rule_id=None)
    assert unmatched.quarantined is True

    # missing hit key
    missing_hint = mapper.map("s3", {})
    assert missing_hint == AclDecision(allowed_groups=("grp_quarantine",), rule_id=None)
    assert missing_hint.quarantined is True

    non_string_hint = mapper.map("s3", {HINT_CHANNEL: ["general"]})
    assert non_string_hint == AclDecision(
        allowed_groups=("grp_quarantine",), rule_id=None
    )


def test_invalid_or_traversal_path_does_not_crash_and_quarantines(
    bucket_settings: None,
) -> None:
    # test that when the path contains invalid characters or traversal sequences,
    # the mapper does not crash and instead quarantines the request.
    from data_onboarding.acl import mapper as mapper_module

    rules = [
        AclRule(
            id="s3-secure-vault-csuite",
            source_system="s3",
            match=PathPrefixMatch(value="/public/"),
            allowed_groups=["grp_c_suite"],
        ),
    ]
    mapper = AclMapper(rules=rules)

    def raise_for_traversal(path: str, strip_prefix: str | None = None) -> str:
        if ".." in path or path.startswith("\x00"):
            raise ValueError(f"Invalid path: {path}")
        return path

    with patch.object(mapper_module, "normalize_path", side_effect=raise_for_traversal):
        decision = mapper.map("s3", {HINT_PATH: "/public/../../etc/passwd"})

    assert decision == AclDecision(allowed_groups=("grp_quarantine",), rule_id=None)
    assert decision.quarantined is True


def test_from_yaml_loads_rules_and_maps_documents(
    tmp_path: Path, bucket_settings: None
) -> None:
    # test that the AclMapper can load rules from a YAML file and correctly map documents based on those rules.

    policy_data = {
        "version": "1.0.0",
        "rules": [
            {
                "id": "yaml_rule_1",
                "source_system": "s3",
                "match": {"type": "path_prefix", "value": "/data/analytics/"},
                "allowed_groups": ["grp_analytics"],
            },
            {
                "id": "yaml_rule_2",
                "source_system": "slack",
                "match": {"type": "channel_name", "values": ["data-eng"]},
                "allowed_groups": ["grp_data_eng"],
            },
            {
                "id": "yaml_rule_3",
                "source_system": "jira",
                "match": {"type": "project_key", "values": ["DE"]},
                "allowed_groups": ["grp_data_eng"],
            },
        ],
    }

    yaml_file = tmp_path / "acl_mapping.yaml"
    yaml_file.write_text(yaml.safe_dump(policy_data), encoding="utf-8")

    mapper = AclMapper.from_yaml(yaml_file, quarantine_group="grp_quarantine")

    assert len(mapper.rules) == 3
    assert (
        mapper.map("s3", {HINT_PATH: "/data/analytics/events.parquet"}).rule_id
        == "yaml_rule_1"
    )
    assert mapper.map("slack", {HINT_CHANNEL: "data-eng"}).rule_id == "yaml_rule_2"
    assert mapper.map("jira", {HINT_PROJECT: "DE"}).rule_id == "yaml_rule_3"


def test_from_yaml_unknown_match_type_raises(
    tmp_path: Path, bucket_settings: None
) -> None:
    # test that loading a YAML file with an unknown match type raises a ValueError.
    bad_policy = {
        "version": "1.0.0",
        "rules": [
            {
                "id": "bad_rule",
                "source_system": "s3",
                "match": {"type": "regex_match", "pattern": ".*"},
                "allowed_groups": ["grp_all"],
            }
        ],
    }
    yaml_file = tmp_path / "invalid_acl_mapping.yaml"
    yaml_file.write_text(yaml.safe_dump(bad_policy), encoding="utf-8")

    with pytest.raises(ValueError, match="Unknown match type"):
        AclMapper.from_yaml(yaml_file)
