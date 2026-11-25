


from typing import Annotated


from fastapi import Depends, HTTPException, status
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer
from data_onboarding.core.security import verify_access_token
bearer_scheme = HTTPBearer()

async def get_current_user(
        credentials: Annotated[
            HTTPAuthorizationCredentials,
            Depends(bearer_scheme)
        ]
) -> dict:
    token = credentials.credentials
    payload = verify_access_token(token)
    return {
        "user_id": payload.get("user_id"),
        "username": payload.get("username"),
        "role": payload.get("role"),
        "organization": payload.get("organization"),
    }

