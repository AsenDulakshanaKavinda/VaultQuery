from collections.abc import Callable
from unittest.mock import patch

import pytest

from data_onboarding.chunkers import token_chunker as token_chunker_module
from data_onboarding.chunkers.token_chunker import TextChunk, TokenChunker


# 1. Initialization & Configuration


@pytest.fixture
def default_token_chunker() -> TokenChunker:
    return TokenChunker()


@pytest.fixture
def custom_token_chunker() -> Callable[..., TokenChunker]:
    def _factory(
        chunk_size: int = 512,
        overlap: int = 64,
        version: str = "1.0.0",
    ) -> TokenChunker:
        return TokenChunker(chunk_size=chunk_size, overlap=overlap, version=version)

    return _factory


def test_default_parameters(default_token_chunker: TokenChunker) -> None:
    assert default_token_chunker.chunk_size == 512
    assert default_token_chunker.overlap == 64
    assert default_token_chunker.version == "1.0.0"
    assert default_token_chunker.tokenizer.name == "cl100k_base"


def test_custom_parameters(custom_token_chunker: Callable[..., TokenChunker]) -> None:
    chunk_size = 500
    overlap = 50
    version = "1.0.0"

    chunker = custom_token_chunker(
        chunk_size=chunk_size,
        overlap=overlap,
        version=version,
    )
    assert chunker.chunk_size == chunk_size
    assert chunker.overlap == overlap
    assert chunker.version == version


def test_invalid_chunk_or_overlap_configuration(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    with pytest.raises(ValueError, match="overlap must be non-negative and less than chunk_size"):
        custom_token_chunker(chunk_size=50, overlap=50, version="1.0.0")

    with pytest.raises(ValueError, match="overlap must be non-negative and less than chunk_size"):
        custom_token_chunker(chunk_size=50, overlap=60, version="1.0.0")

    with pytest.raises(ValueError, match="overlap must be non-negative and less than chunk_size"):
        custom_token_chunker(chunk_size=50, overlap=-1, version="1.0.0")

    with pytest.raises(ValueError, match="chunk_size must be positive"):
        custom_token_chunker(chunk_size=0, overlap=0, version="1.0.0")


# 2. Core Chunking & Sliding-Window Math


def test_text_shorter_than_or_equal_to_chunk_size(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunker = custom_token_chunker(chunk_size=20, overlap=5, version="1.0.0")
    text = "Short contract clause for testing."
    tokens = chunker.tokenizer.encode(text)
    assert len(tokens) <= 20

    chunks = chunker.create_chunk(text=text, document_id="doc_short")
    assert len(chunks) == 1
    assert chunks[0].document_id == "doc_short"
    assert chunks[0].chunk_index == 0
    assert chunks[0].chunker_version == "1.0.0"
    assert chunks[0].text_chunk == chunker.tokenizer.decode(tokens)


def test_text_spanning_multiple_chunks_with_overlap(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunk_size = 10
    overlap = 3
    step = chunk_size - overlap
    chunker = custom_token_chunker(chunk_size=chunk_size, overlap=overlap, version="1.0.0")

    base_tokens = chunker.tokenizer.encode(
        "alpha beta gamma delta epsilon zeta eta theta iota kappa "
    )
    tokens = base_tokens[:24]
    text = chunker.tokenizer.decode(tokens)

    chunks = chunker.create_chunk(text=text, document_id="doc_multi")
    expected_starts = list(range(0, len(tokens), step))
    assert [c.chunk_index for c in chunks] == expected_starts
    assert len(chunks) == len(expected_starts)

    for prev_chunk, next_chunk in zip(chunks, chunks[1:]):
        prev_tokens = chunker.tokenizer.encode(prev_chunk.text_chunk)
        next_tokens = chunker.tokenizer.encode(next_chunk.text_chunk)
        assert prev_tokens[-overlap:] == next_tokens[:overlap]


def test_final_partial_chunk(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunk_size = 8
    overlap = 2
    chunker = custom_token_chunker(chunk_size=chunk_size, overlap=overlap, version="1.0.0")

    base_tokens = chunker.tokenizer.encode(
        "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda "
    )
    tokens = base_tokens[:11]  # 11 tokens -> chunk 0: [0:8], chunk 1: [6:11] (5 tokens)
    text = chunker.tokenizer.decode(tokens)

    chunks = chunker.create_chunk(text=text, document_id="doc_partial")
    assert len(chunks) == 2
    assert chunks[0].chunk_index == 0
    assert chunks[1].chunk_index == 6
    assert chunker.tokenizer.encode(chunks[1].text_chunk) == chunker.tokenizer.encode(
        chunker.tokenizer.decode(tokens[6:11])
    )


def test_exact_multiple_of_step_size(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunk_size = 6
    overlap = 2
    step = chunk_size - overlap  # 4
    chunker = custom_token_chunker(chunk_size=chunk_size, overlap=overlap, version="1.0.0")

    tokens = chunker.tokenizer.encode("one two three four five six seven eight ")[:8]
    text = chunker.tokenizer.decode(tokens)

    chunks = chunker.create_chunk(text=text, document_id="doc_exact_step")
    assert [c.chunk_index for c in chunks] == [0, step]
    assert len(chunks) == 2


# 3. Empty, Whitespace & Unicode / Special Text


def test_empty_string_input(default_token_chunker: TokenChunker) -> None:
    chunks = default_token_chunker.create_chunk(text="", document_id="doc_empty")
    assert chunks == []


def test_whitespace_and_newlines_round_trip(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunker = custom_token_chunker(chunk_size=50, overlap=5, version="1.0.0")
    text = "Line one\n\n\tIndented line two   \r\nLine three"

    chunks = chunker.create_chunk(text=text, document_id="doc_ws")
    assert len(chunks) == 1
    expected_decoded = chunker.tokenizer.decode(chunker.tokenizer.encode(text))
    assert chunks[0].text_chunk == expected_decoded


def test_unicode_and_emojis_across_chunks(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunker = custom_token_chunker(chunk_size=5, overlap=1, version="1.0.0")
    text = "Hello 🚀🌍! Café résumé — 日本語テスト and αβγδ."

    chunks = chunker.create_chunk(text=text, document_id="doc_unicode")
    assert len(chunks) >= 2
    for chunk in chunks:
        assert isinstance(chunk.text_chunk, str)
        assert len(chunk.text_chunk) > 0


# 4. Metadata, Chunk IDs & Model Fields


def test_text_chunk_fields_and_types(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunker = custom_token_chunker(chunk_size=20, overlap=2, version="v2.1")
    chunks = chunker.create_chunk(text="Audit log entry #42.", document_id="doc_meta")

    assert len(chunks) == 1
    chunk = chunks[0]
    assert isinstance(chunk, TextChunk)
    assert isinstance(chunk.document_id, str) and chunk.document_id == "doc_meta"
    assert isinstance(chunk.chunk_index, int) and chunk.chunk_index == 0
    assert isinstance(chunk.chunk_id, str) and bool(chunk.chunk_id)
    assert isinstance(chunk.text_chunk, str) and bool(chunk.text_chunk)
    assert isinstance(chunk.chunker_version, str) and chunk.chunker_version == "v2.1"


def test_chunk_index_step_progression(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunk_size = 8
    overlap = 3
    step = chunk_size - overlap  # 5
    chunker = custom_token_chunker(chunk_size=chunk_size, overlap=overlap, version="v1.0")

    text = "word " * 30
    chunks = chunker.create_chunk(text=text, document_id="doc_idx")
    indices = [c.chunk_index for c in chunks]
    assert indices == [idx * step for idx in range(len(chunks))]


def test_make_chunk_id_called_with_doc_id_and_index(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunker = custom_token_chunker(chunk_size=6, overlap=2, version="v1.0")
    text = "alpha beta gamma delta epsilon zeta eta theta"
    recorded_calls: list[tuple[str, int]] = []

    def fake_make_chunk_id(doc_id: str, chunk_index: int) -> str:
        recorded_calls.append((doc_id, chunk_index))
        return f"{doc_id}::idx={chunk_index}"

    with patch.object(token_chunker_module, "make_chunk_id", side_effect=fake_make_chunk_id):
        chunks = chunker.create_chunk(text=text, document_id="doc_id_check")

    expected_indices = [c.chunk_index for c in chunks]
    assert recorded_calls == [("doc_id_check", idx) for idx in expected_indices]
    assert [c.chunk_id for c in chunks] == [
        f"doc_id_check::idx={idx}" for idx in expected_indices
    ]


def test_create_chunk_is_deterministic(
    custom_token_chunker: Callable[..., TokenChunker],
) -> None:
    chunker = custom_token_chunker(chunk_size=12, overlap=3, version="v1.0")
    text = "Deterministic chunking ensures repeatable vector embeddings across runs."

    first_run = chunker.create_chunk(text=text, document_id="doc_det")
    second_run = chunker.create_chunk(text=text, document_id="doc_det")
    assert first_run == second_run