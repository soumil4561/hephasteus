package main

import "errors"

var ErrNoInputImage = errors.New("no input image")
var ErrFailedToOpenImage = errors.New("opening source image failed")
var ErrFailedToOpenOutput = errors.New("opening output image failed")

var ErrCropSpecInvalid = errors.New("invalid crop spec")
var ErrCropSpecConvertFailed = errors.New("cannot convert crop spec")
var ErrResizeSpecInvalid = errors.New("invalid resize spec")
var ErrFilterSpecInvalid = errors.New("invalid filter spec")
var ErrFormatSpecInvalid = errors.New("invalid format spec")
var ErrQualitySpecInvalid = errors.New("invalid quality spec")
var ErrFlipSpecFailed = errors.New("flip spec invalid")
var ErrRotateSpecInvalid = errors.New("invalid rotate spec")
