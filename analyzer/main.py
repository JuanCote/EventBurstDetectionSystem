from fastapi import FastAPI
from pydantic import BaseModel

app = FastAPI()


class AnalyzePayload(BaseModel):
    user_id: str
    window_seconds: int
    events_count: int
    detected_at: int


@app.post("/analyze")
def analyze(payload: AnalyzePayload) -> dict:
    print(payload.model_dump())
    return {"status": "ok"}
