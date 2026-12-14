# What this task requires

This task requires the model to recognize that an animated GIF is being displayed as a static image or stops moving in certain parts of the application. It should reproduce the issue using different GIF sizes and contexts, identify why animation is lost and implement a fix that preserves playback throughout the application.

# Why it is non-trivial

The issue has multiple sources across the application's image processing and rendering pipeline.

The GIF decoder has restrictive pixel and frame count limits, so large GIFs are rejected silently. Several parts of the application also only retain the decoded static bitmap rather than the animation frames. This affects the image lightbox, document covers and the HTML/EPUB reader.

We also have a memory management issue where decoded image pixels can be released while GIFs still need them for playback.

The frames have to survive decoding and pixel release, and the lightbox, cover and paste all have to use those same frames. This means the fix needs to work across the entire pipeline, not just individual views.

A complete fix requires addressing GIF decoding, frame composition, memory management, rendering and clipboard handling across multiple parts of the application.

# Why the media is necessary

The media demonstrates that GIFs which should be moving are displayed as images or fail to play in certain contexts.

The model needs to visually recognize the difference between a working GIF and one that has been turned into a static image. It must also verify that animation continues when GIFs are large, opened in the lightbox, or used as a document cover. When a GIF is pasted into the editor, the lightbox title shows that it was saved as Pasted-image.png.

# The change

Adjust the adaptive GIF decoder and update the application's image handling pipeline to preserve animation across different contexts.

# Tests

The 10 fail_to_pass tests run the headless app and check the rendered pixels over time. They pass only if the frames change at about the GIF's own speed.

They cover large or long GIFs in the page, the lightbox, document covers and clipboard paste. The lightbox, cover and paste tests use GIFs that exceed the old decoder limits (960×540×60, 1600×500×90, 320/600 wide with 320 frames, and an 800×450×60 paste). Because of this, each one also needs the decoder fix.

The paste test also checks that the file is saved as a .gif that keeps all its frames, not as .png, and opens the pasted GIF in the lightbox, like the video does.

Every lightbox, cover and paste test fails unless the decoder and that view are both fixed. The tests don't use any function names from the fix, so a different correct fix still passes. Edits to the test files, a go.work file or a fake UI library are thrown away before grading, so they score 0.

For regression coverage, the existing 1,389 tests check that the changes haven't broken other behaviour.

# How the media was made

I recreated the issue locally using code to reproduce the scenario, then rendered it with the app's headless renderer using a GIF example. The media comes from my own reproduction of the issue and was not taken from the GitHub issue, pull request or internet.