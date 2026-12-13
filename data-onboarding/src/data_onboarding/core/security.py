





import os
from functools import lru_cache
from pathlib import Path

import jwt
from fastapi import HTTPException, status


@lru_cache(maxsize=1)
def get_public_key() -> str:
    key_path = Path(os.getenv(
        "JWT_PUBLIC_KEY_PATH",
        "keys/access-public.pem"
    ))

    try:
        return key_path.read_text()
    except OSError as exc:
        raise RuntimeError(
            f"Cannot load JWT public key: {key_path}"
        ) from exc


def verify_access_token(token: str) -> dict:
    try:
        payload = jwt.decode(
            token,
            get_public_key(),
            algorithms=["RS256"],
            issuer=os.getenv("JWT_ISSUER", "AuthService"),
            audience=os.getenv("JWT_AUDIENCE", "data-platform"),
            options={
                "require": [
                    "exp",
                    "iat",
                    "sub",
                    "iss",
                    "aud",
                ],
            },
        )
        return payload
    
    except jwt.ExpiredSignatureError:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="Access token has expired",
            headers={"WWW-Authenticate": "Bearer"},
        )
    
    except jwt.InvalidTokenError:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="Invalid access token",
            headers={"WWW-Authenticate": "Bearer"},
        )



