from typing import Annotated, Any, Literal

from pydantic import BaseModel, ConfigDict, Field, StringConstraints, model_validator

# GroupName: ^grp_[a-z0-9_]+$
GroupName = Annotated[str, StringConstraints(pattern="^grp_[a-z0-9_]+$")]

# hint keys
HINT_PATH = "path"
HINT_CHANNEL = "channel_name"
HINT_PROJECT = "project_key"

# data sources
SourceSystem = Literal["s3", "sharepoint", "slack", "jira"]


class PathPrefixMatch(BaseModel):
    """
    A model representing a path prefix match.
    used for sharepoint and s3, wraps a dir path string prefix
    - type - the type of match, always "path_prefix"
    - value - the path prefix string (e.g., "/SharePoint/Legal/Contracts/").
    """

    model_config = ConfigDict(frozen=True)
    type: Literal["path_prefix"] = "path_prefix"
    value: str


class ChannelNameMatch(BaseModel):
    """
    A model representing a channel name match.
    used for slack, contains a list of channel names to match against.
    - type - the type of match, always "channel_name"
    - values - a list of channel names (e.g., ["general", "announcements"]).
    """

    model_config = ConfigDict(frozen=True)
    type: Literal["channel_name"] = "channel_name"
    values: list[str]  # e.g., ["general", "announcements"]


class ProjectKeyMatch(BaseModel):
    """
    A model representing a project key match.
    used for jira, contains a list of project keys to match against.
    - type - the type of match, always "project_key"
    - values - a list of project key identifiers (e.g., ["WH", "IT"]).
    """

    model_config = ConfigDict(frozen=True)
    type: Literal["project_key"] = "project_key"
    values: list[str]  # e.g., ["IT", "WH"]


"""
The policy uses tagged union variants (AclMatch) to structure match rules depending on the source system:
- PathPrefixMatch: Used for sharepoint and s3. Wraps a directory path string prefix
    (e.g., "/SharePoint/Legal/Contracts/").
- ChannelNameMatch: Used for slack. Contains a list of channel names
    (e.g., ["general", "announcements"]).
- ProjectKeyMatch: Used for jira. Contains a list of project key identifiers
    (e.g., ["WH", "IT"]).
"""
AclMatch = PathPrefixMatch | ChannelNameMatch | ProjectKeyMatch


class AclRule(BaseModel):
    """
    maps a specific location match (PathPrefixMatch, ChannelNameMatch, ProjectKeyMatch)
    within a source system to a list of allowed security groups.
    allowed_groups can never by empty
    - id - a unique identifier for the rule (e.g., "rule_001")
    - source_system - the source system (e.g., "s3", "sharepoint", "slack", "jira")
    - match - the match criteria (AclMatch)
    - allowed_groups - a list of security groups that are granted access (e.g., ["grp_admins", "grp_engineering"])
    - confidentiality - an optional string indicating the confidentiality level (e.g., "confidential", "public")
    - content_type - an optional string indicating the content type (e.g., "text/plain", "application/pdf")
    """

    model_config = ConfigDict(frozen=True)
    id: str
    source_system: SourceSystem
    match: AclMatch
    allowed_groups: list[GroupName]
    confidentiality: str | None = None
    content_type: str | None = None

    @model_validator(mode="after")
    def validate_allowed_groups_non_empty(self) -> "AclRule":
        """
        Ensures that the allowed_groups list is non-empty.

        Raises:
            ValueError if the list is empty.
        Returns
            The AclRule instance if validation passes.
        """
        if not self.allowed_groups:
            raise ValueError("allowed_groups must be non-empty")
        return self


class AclMapping(BaseModel):
    """
    Represents the loaded policy configuration from config/acl_mapping.yaml,
    containing a version string and an ordered list of AclRule objects
    (where rule order dictates priority).
    - version - a string indicating the version of the ACL mapping (e.g., "1.0.0")
    - rules - an ordered list of AclRule objects, where the order dictates priority
    """

    model_config = ConfigDict(frozen=True)
    version: str
    rules: list[AclRule]


class Group(BaseModel):
    """
    Represents a security group with a level, label, and inheritance information.
    - level - an integer indicating the group's level (e.g., 1, 2, 3)
    - label - a string label for the group (e.g., "Engineering", "HR")
    - inherits - a list of GroupName strings indicating which groups this group inherits permissions from
    """

    model_config = ConfigDict(frozen=True)
    level: int
    label: str
    inherits: list[GroupName] = Field(default_factory=list)


class GroupHierarchy(BaseModel):
    """
    Represents the overall permission structure loaded from config/group_hierarchy.yaml.
    Stores evaluation mode (explicit vs. inherit), global groups (always_granted, e.g., ["grp_all"]),
    and mappings from authentication roles to base groups (role_claim_to_group).
    - mode - a string indicating the evaluation mode, either "explicit" or "inherit"
    - always_granted - a list of GroupName strings that are always granted access (e.g., ["grp_all"])
    - groups - a dictionary mapping GroupName strings to Group objects
    - role_claim_to_group - a dictionary mapping role claims to GroupName strings
    """

    model_config = ConfigDict(frozen=True)
    mode: Literal["explicit", "inherit"]
    always_granted: list[GroupName]
    groups: dict[GroupName, Group]
    role_claim_to_group: dict[str, GroupName]


class UserContext(BaseModel):
    """
    object created for an authenticated user query.
    Contains user_id, org_id, and a frozenset of resolved groups.
    Includes a validator ensuring no user context can be created with an empty group set.
    - user_id - a string representing the unique identifier of the user (e.g., "user_123")
    - org_id - a string representing the unique identifier of the organization (e.g., "org_456")
    - groups - a frozenset of GroupName strings representing the groups the user belongs to (e.g., frozenset(["grp_admins", "grp_engineering"]))
    """

    model_config = ConfigDict(frozen=True)
    user_id: str
    org_id: str
    groups: frozenset[GroupName]

    @model_validator(mode="after")
    def validate_groups_non_empty(self) -> "UserContext":
        """
        Ensures that the groups frozenset is non-empty.

        Raises:
            ValueError if the groups frozenset is empty.
        Returns:
            The UserContext instance if validation passes.
        """
        if not self.groups:
            raise ValueError("groups must be non-empty")
        return self


class SourceDocument(BaseModel):
    """
    Represents a source document with its system, path, and associated ACL hints.
    - source_system - a string indicating the source system (e.g., "s3", "sharepoint", "slack", "jira")
    - acl_hints - a dictionary containing ACL hints relevant to the source document (e.g.,
    """

    model_config = ConfigDict(frozen=True)
    source_system: SourceSystem
    acl_hints: dict[str, Any]


class Chunk(BaseModel):
    """
    Represents a chunk of text extracted from a source document, along with its metadata and access control information.
    - org_id - a string representing the unique identifier of the organization (e.g., "org_456")
    - doc_id - a string representing the unique identifier of the document (e.g., "doc_789")
    - chunk_index - a string representing the index of the chunk
    - source_system - the source system (e.g., "s3", "sharepoint", "slack", "jira")
    - source_url - a string representing the URL of the source document
    - text - text chuck created from the document
    - chunker_version - string indicating the version of the chucker version (e.g., "1.0.0")
    - allowed_groups - tuple of all the allowed groups
    """

    model_config = ConfigDict(frozen=True)
    org_id: str
    doc_id: str
    chunk_index: str
    source_system: str
    source_url: str
    text: str
    chunker_version: str
    allowed_groups: tuple[GroupName, ...]  # Non-empty, deduplicated, sorted
