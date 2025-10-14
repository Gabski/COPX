"""Random number source for COPX."""

import random
import logging
from typing import Dict, Any

logger = logging.getLogger(__name__)

def get_stats() -> Dict[str, Any]:
    """Get random number between 1 and 100."""
    number = random.randint(1, 100)
    logger.debug(f"Generated random number: {number}")
    return {
        "value": number,
        "range": "1-100"
    }
