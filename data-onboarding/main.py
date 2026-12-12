from data_onboarding.acl.acl import AclRule, PathPrefixMatch
from data_onboarding.acl.mapper import AclMapper

if __name__ == "__main__":
    path_prefix_match = PathPrefixMatch(type="path_prefix",value="/SharePoint/Public/SOPs/")
    acl_rule = AclRule(id="test_id",source_system="s3",match=path_prefix_match,allowed_groups=["grp_tier1_support"],confidentiality=None,content_type=None)
    acl_mapper = AclMapper([acl_rule])
    map = acl_mapper.map(source_system="s3", acl_hints={})
    print("------- map -------")
    print(map)
    print("------- map -------")
    acl_mapper.from_yaml("/home/rapter/projects/VaultQuery/data-onboarding/config/acl_mapping.yaml")

