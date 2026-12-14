# The definition of good lives in a repo no agent can access

Rubrics and the definition of ready live in `floatilla-rubrics`. No agent is ever given a token for it, and the egress proxy blocks it. Only the user changes it. Because floatilla agents work on floatilla's own code, a guard written in our code could itself be changed by an agent and merged autonomously. GitHub access control can't be. Keeping it unreadable also stops agents from tuning their output to the rubric. Core reads rubrics as mounted config.

## Amendment (2026-12-13): the definition of ready is visible, its scoring is not

Readiness and refiner runs receive the **definition of ready** in `RunInit`, because applying it is their job. Their **quality is judged by hidden rubrics** in `floatilla-rubrics` and, above all, by outcome labels: did the refined ticket merge first time, or did it bounce back, get rewritten or get reverted? Ticking the visible checklist therefore doesn't improve an agent's score. The **definition of good** is never provisioned to any agent.
