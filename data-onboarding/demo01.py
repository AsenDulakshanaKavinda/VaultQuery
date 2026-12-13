from data_onboarding.chunkers.token_chunker import TokenChunker  # adjust import path

chunker = TokenChunker(chunk_size=512, overlap=64, version="1.0.0")
chunks = chunker.create_chunk(
    text="how are u content goes here...",
    document_id="doc_789",
)

for chunk in chunks:
    print(chunk.chunk_id, chunk.chunk_index, len(chunk.text_chunk))