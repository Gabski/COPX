"""NBP Gold price source for COPX."""

import datetime
import logging
import requests
from typing import Any, Dict, Optional

logger = logging.getLogger(__name__)

def get_gold_price() -> Optional[Dict[str, Any]]:
    """Get current gold price from NBP API."""
    try:
        session = requests.Session()
        session.headers.update({
            "Accept": "application/json",
            "User-Agent": "COPX/0.1.0 Gold Price Monitor"
        })
        
        response = session.get("https://api.nbp.pl/api/cenyzlota/today")
        response.raise_for_status()
        data = response.json()
        
        if data and len(data) > 0:
            gold_info = data[0]
            current_time = datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S")
            
            return {
                "price": float(gold_info["cena"]),
                "timestamp": gold_info["data"],
                "last_update": current_time
            }
        
        return None
        
    except Exception as e:
        logger.error(f"Error getting gold price: {e}")
        return None
