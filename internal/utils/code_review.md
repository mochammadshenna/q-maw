# Code Review

### Introduction

A code review is process where someone other than the author(s) of a piece of code examines that code.
At the Team, we use code review to maintain the quality of our code and products.
This documentation is the canonical description of team code review processes and policies.
This page is an overview of our code review process. There are two other large documents that are a part of this guide:
  > **How To Do A Code Review**: A detailed guide for code reviewers.
  
  > **The PR Author Guide**: A detailed guide for developers whose PR's are going through review.
****

### What Do Code Reviewers Look For?

Code reviews should look at:
    - **Design**: Is the code well-designed and appropriate for your system?
    - **Functionality**: Does the code behave as the author likely intended? Is the way the cide behaves good for its users?
    - **Complexity**: Could the code be made simpler? Would another developers be able to easily understand and use this code when they come across it in the future?
    - **Tests**: Does the code have  correct and well-designed automated tests?
    - **Naming**: Did the developer choose clear names for variables, classes, methods,m etc.?
    - **Comments**: Are the comments clear and useful?
    - **Style**: Does the code follow our style guides?
    - **Documentation**: Did the developer also update relevant documentation?
****

### Picking the Best Reviewers

In general, you want to find the best reviewers you can who are capable of responding to your review within a reasonable period of time.

The best reviewers is the person who will able to give you the most thorough and correct review for the piece of code you are writing. This usually means the owners(s) of the code, who may or may not be the people in the OWNERS file. Sometimes this means asking different people to review different parts of the PR.

### In-Person Reviews (and Pair Programming)

If you pair-programmed a piece of code with somebody who was qualified to do a good code review on it, you still need to ask for code review from somebody else.
