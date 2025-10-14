"""COPX Program Loader."""

import glob
import os
from pathlib import Path
from typing import Dict, List, Optional, Tuple

import toml

from .engine import Engine, Rule

class ProgramLoader:
    """Loads and manages COPX program components."""
    
    def __init__(self, program_dir: str):
        self.program_dir = Path(program_dir)
        self.config_path = self.program_dir / 'copx.toml'
        self.rules: List[Rule] = []
    
    def _load_rule(self, path: str) -> Rule:
        """Load a single rule from .copx file."""
        with open(path) as f:
            content = f.read()
            name = content.split('RULE')[1].split('PRIORITY')[0].strip()
            priority = int(content.split('PRIORITY')[1].split(':')[0].strip())
            condition = content.split('WHEN')[1].split('DO')[0].strip()
            action = content.split('DO')[1].strip()
            
            return Rule(name, priority, condition, action)
    
    def load_rules(self) -> List[Rule]:
        """Load all rules from the project."""
        rules = []
        rule_paths = []
        
        config = toml.load(self.config_path)
        for pattern in config.get('rules', {}).get('paths', []):
            pattern_path = self.program_dir / pattern
            rule_paths.extend(glob.glob(str(pattern_path)))
        
        for path in rule_paths:
            rule = self._load_rule(path)
            rules.append(rule)
        
        return rules
    
    def create_engine(self) -> Engine:
        """Create and configure an engine with loaded components."""
        # Create engine with config
        engine = Engine(str(self.config_path))
        
        # Load rules
        for rule in self.load_rules():
            engine.add_rule(rule)
        
        # Load context sources
        engine.context_manager.load_sources(str(self.program_dir))
        
        return engine