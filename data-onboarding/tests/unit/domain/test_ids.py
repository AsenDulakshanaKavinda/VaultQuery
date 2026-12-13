import uuid

import pytest

from data_onboarding.domain.ids import NAMESPACE, SEP, make_chunk_id, make_doc_id



def test_make_doc_id_is_deterministic_valid_uuid5() -> None:
    first = make_doc_id("org_acme", "s3", "/docs/policy.pdf")
    second = make_doc_id("org_acme", "s3", "/docs/policy.pdf")

    assert first == second
    parsed = uuid.UUID(first)
    assert parsed.version == 5

    expected = str(
        uuid.uuid5(NAMESPACE, f"org_acme{SEP}s3{SEP}/docs/policy.pdf")
    )
    assert first == expected


def test_make_doc_id_preserves_case_sensitivity() -> None:
    lower_doc = make_doc_id("org_acme", "jira", "proj-101")
    upper_doc = make_doc_id("org_acme", "jira", "PROJ-101")
    diff_org = make_doc_id("ORG_ACME", "jira", "proj-101")
    diff_source = make_doc_id("org_acme", "Jira", "proj-101")

    assert lower_doc != upper_doc
    assert lower_doc != diff_org
    assert lower_doc != diff_source


def test_make_doc_id_avoids_naive_concatenation_collisions() -> None:
    id_one = make_doc_id("org_a", "s3", "bc/file.txt")
    id_two = make_doc_id("org_ab", "s3", "c/file.txt")

    assert id_one != id_two


@pytest.mark.parametrize(
    ("org_id", "source_system", "source_id", "expected_field"),
    [
        ("", "s3", "/a.txt", "org_id"),
        ("   ", "s3", "/a.txt", "org_id"),
        ("org_1", "", "/a.txt", "source_system"),
        ("org_1", "  \t\n ", "/a.txt", "source_system"),
        ("org_1", "s3", "", "source_id"),
        ("org_1", "s3", "   ", "source_id"),
    ],
)
def test_make_doc_id_rejects_empty_or_whitespace_inputs(
    org_id: str,
    source_system: str,
    source_id: str,
    expected_field: str,
) -> None:
    with pytest.raises(ValueError, match=f"{expected_field} must be a non-empty string"):
        make_doc_id(org_id, source_system, source_id)


@pytest.mark.parametrize(
    ("org_id", "source_system", "source_id", "expected_field"),
    [
        (f"org{SEP}1", "s3", "/a.txt", "org_id"),
        ("org_1", f"s3{SEP}x", "/a.txt", "source_system"),
        ("org_1", "s3", f"/a{SEP}txt", "source_id"),
    ],
)
def test_make_doc_id_rejects_separator_in_inputs(
    org_id: str,
    source_system: str,
    source_id: str,
    expected_field: str,
) -> None:
    with pytest.raises(
        ValueError, match=f"{expected_field} must not contain the separator character"
    ):
        make_doc_id(org_id, source_system, source_id)


def test_make_chunk_id_is_deterministic_and_varies_by_doc_or_index() -> None:
    doc_a = make_doc_id("org_acme", "s3", "/a.pdf")
    doc_b = make_doc_id("org_acme", "s3", "/b.pdf")

    c_a_0_first = make_chunk_id(doc_a, 0)
    c_a_0_second = make_chunk_id(doc_a, 0)
    c_a_1 = make_chunk_id(doc_a, 1)
    c_b_0 = make_chunk_id(doc_b, 0)

    assert c_a_0_first == c_a_0_second
    assert uuid.UUID(c_a_0_first).version == 5
    assert c_a_0_first != c_a_1
    assert c_a_0_first != c_b_0


@pytest.mark.parametrize("bad_doc_id", ["", "   ", f"doc{SEP}1"])
def test_make_chunk_id_rejects_invalid_doc_id(bad_doc_id: str) -> None:
    with pytest.raises(ValueError, match="doc_id"):
        make_chunk_id(bad_doc_id, 0)