from datetime import datetime

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel, Field


app = FastAPI()
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


class ShortURLAnalyticsResponse(BaseModel):
    short_code: str = Field(alias="shortCode")
    total_clicks: int = Field(alias="totalClicks")
    lastClickedAt: datetime = Field(alias="lastClickedAt")


@app.get("/{url}", response_model=ShortURLAnalyticsResponse)
async def get_short_url_analytics(url: str) -> ShortURLAnalyticsResponse:
    return ShortURLAnalyticsResponse(
        shortCode="example",
        totalClicks=0,
        lastClickedAt=datetime.now(),
    )
    







