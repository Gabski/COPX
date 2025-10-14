"""COPX Context Manager - Handles context sources and updates."""

import importlib.util
import logging
import time
from pathlib import Path
from typing import Any, Dict, List, Optional

import toml

logger = logging.getLogger(__name__)

class ContextSource:
    """Base class for context sources."""
    
    def __init__(self, name: str, module_path: str, config: Dict[str, Any]):
        self.name = name
        self.module = self._load_module(module_path)
        self.config = config
        self.last_poll = 0
        self.poll_interval = self._parse_duration(config.get('refresh_interval', '60s'))
        
        # Initialize if needed
        if hasattr(self.module, 'initialize'):
            self.module.initialize()
    
    def _load_module(self, module_path: str) -> Any:
        """Load Python module from path."""
        module_name = Path(module_path).stem
        spec = importlib.util.spec_from_file_location(module_name, module_path)
        if spec is None or spec.loader is None:
            raise ImportError(f"Could not load module: {module_path}")
        
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        return module
    
    def _parse_duration(self, duration: str) -> float:
        """Parse duration string (e.g., '60s', '5m') to seconds."""
        unit = duration[-1]
        value = float(duration[:-1])
        if unit == 's':
            return value
        elif unit == 'm':
            return value * 60
        elif unit == 'h':
            return value * 3600
        raise ValueError(f"Invalid duration unit: {unit}")
    
    def should_poll(self) -> bool:
        """Check if source should be polled."""
        now = time.time()
        return now - self.last_poll >= self.poll_interval
    
    def poll(self) -> Optional[Dict[str, Any]]:
        """Poll source for new data."""
        if not self.should_poll():
            return None
            
        try:
            # Get data from source
            if hasattr(self.module, 'get_stats'):
                data = self.module.get_stats()
            elif hasattr(self.module, 'get_gold_price'):
                data = self.module.get_gold_price()
            else:
                raise AttributeError(f"No data getter found in module {self.name}")
            
            self.last_poll = time.time()
            return data
            
        except Exception as e:
            logger.error(f"Error polling source {self.name}: {e}")
            return None

class ContextManager:
    """Manages context sources and updates."""
    
    def __init__(self, config_path: str):
        self.config = self._load_config(config_path)
        self.sources: List[ContextSource] = []
        self.state: Dict[str, Any] = {}
    
    def _load_config(self, config_path: str) -> Dict[str, Any]:
        """Load configuration from TOML file."""
        return toml.load(config_path)
    
    def load_sources(self, project_dir: str) -> None:
        """Load all context sources."""
        sources_dir = Path(project_dir) / "sources"
        if not sources_dir.exists():
            return
            
        policies = self.config.get('policies', {})
        refresh_intervals = policies.get('refresh_interval', {})
        
        for source_file in sources_dir.glob("*.py"):
            name = source_file.stem
            config = {
                'refresh_interval': refresh_intervals.get(name, '60s'),
                'retry': policies.get('retry', {})
            }
            source = ContextSource(name, str(source_file), config)
            self.sources.append(source)
            logger.info(f"Loaded context source: {name}")
    
    def update(self) -> Dict[str, Any]:
        """Update context from all sources."""
        updates = {}
        
        for source in self.sources:
            data = source.poll()
            if data is not None:
                updates[source.name] = data
                logger.debug(f"Context source {source.name} updated: {data}")
                # Update state with source name as key
                if source.name == "random_number":
                    self.state["random"] = data
                elif source.name == "nbp_gold":
                    self.state["gold"] = data
                else:
                    self.state[source.name] = data
        
        return updates
